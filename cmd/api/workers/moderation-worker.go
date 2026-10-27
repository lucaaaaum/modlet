package workers

import (
	"context"
	"errors"
	"fmt"
	"modlet/ent"
	"modlet/ent/mcpserver"
	"modlet/ent/provider"
	"modlet/ent/report"
	"modlet/internal/application/uow"
	"modlet/internal/domain/moderation"
	fantasymoderator "modlet/internal/infrastructure/fantasy"
	"time"

	"charm.land/log/v2"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
)

type ModerationArgs struct {
	ReportId uuid.UUID `json:"report_id"`
}

func (ModerationArgs) Kind() string {
	return "moderation"
}

type ModerationWorker struct {
	uow *uow.Manager
	river.WorkerDefaults[ModerationArgs]
}

func NewModerationWorker(uow *uow.Manager) *ModerationWorker {
	return &ModerationWorker{
		uow: uow,
	}
}

// Work keeps the moderation call outside any transaction, because it can take
// minutes and would otherwise hold a database connection open the whole time.
func (w *ModerationWorker) Work(ctx context.Context, job *river.Job[ModerationArgs]) error {
	log.Infof("starting job %v with args: %+v", job.ID, job.Args)

	err := w.moderate(ctx, job.Args)
	if errors.Is(err, errReportNotPending) {
		log.Infof("skipping job %v: report %s is no longer pending", job.ID, job.Args.ReportId)
		return nil
	}
	if err != nil {
		return err
	}
	log.Infof("finished job %v with args: %+v", job.ID, job.Args)

	return nil
}

// errReportNotPending marks a job whose report was already handled, which
// happens when River retries a job whose review was committed before the job
// itself could be marked as completed.
var errReportNotPending = errors.New("report is no longer pending")

func (w *ModerationWorker) moderate(ctx context.Context, args ModerationArgs) error {
	reportEntity, err := w.load(ctx, args)
	if err != nil {
		return err
	}

	providerEntity := reportEntity.Edges.Provider
	moderator, err := fantasymoderator.NewFantasyModerator(fantasymoderator.ProviderConfig{
		Kind:    providerEntity.Kind,
		BaseURL: providerEntity.BaseURL,
		APIKey:  providerEntity.APIKey,
	})
	if err != nil {
		return err
	}

	mcpServers := make([]moderation.MCPServer, len(reportEntity.Edges.McpServers))
	for i, mcpServer := range reportEntity.Edges.McpServers {
		mcpServers[i] = moderation.MCPServer{Name: mcpServer.Name, URL: mcpServer.URL}
	}

	request := moderation.ModerationRequest{
		Model:      reportEntity.Model,
		Effort:     reportEntity.Effort,
		MCPServers: mcpServers,
		Payload:    reportEntity.Payload,
	}
	if profileEntity := reportEntity.Edges.Profile; profileEntity != nil {
		request.SystemPrompt = profileEntity.SystemPrompt
		request.MaxSteps = profileEntity.MaxSteps
	}

	response, err := moderator.Moderate(ctx, request)
	if err != nil {
		return fmt.Errorf("moderating report %s: %w", reportEntity.ID, err)
	}

	return w.persist(ctx, reportEntity, response)
}

func (w *ModerationWorker) load(ctx context.Context, args ModerationArgs) (*ent.Report, error) {
	var reportEntity *ent.Report
	err := w.uow.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		reportEntity, err = client.Report.Query().
			Where(report.ID(args.ReportId)).
			WithProvider().
			WithProfile().
			WithMcpServers(func(query *ent.MCPServerQuery) {
				query.Where(mcpserver.StatusEQ(mcpserver.StatusActive))
			}).
			Only(ctx)
		if err != nil {
			return fmt.Errorf("loading report %s: %w", args.ReportId, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if reportEntity.Status != report.StatusPending {
		return nil, errReportNotPending
	}
	if reportEntity.Edges.Provider.Status != provider.StatusActive {
		return nil, fmt.Errorf("provider %s is inactive", reportEntity.Edges.Provider.Name)
	}
	return reportEntity, nil
}

func (w *ModerationWorker) persist(ctx context.Context, reportEntity *ent.Report, response *moderation.ModerationResponse) error {
	return w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}

		// The report is updated before the review is created so its row lock
		// serializes concurrent runs of the same job: the second one blocks,
		// then sees the report already reviewed and matches no row.
		_, err = client.Report.UpdateOneID(reportEntity.ID).
			Where(report.StatusEQ(report.StatusPending)).
			SetStatus(report.StatusReviewed).
			SetReviewedAt(time.Now().UTC()).
			Save(ctx)
		if ent.IsNotFound(err) {
			return errReportNotPending
		}
		if err != nil {
			return fmt.Errorf("marking report %s as reviewed: %w", reportEntity.ID, err)
		}

		_, err = client.Review.Create().
			SetReportID(reportEntity.ID).
			SetReportSummary(response.ReportSummary).
			SetReviewSummary(response.ReviewSummary).
			SetStatus(response.Status).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("creating review for report %s: %w", reportEntity.ID, err)
		}
		return nil
	})
}
