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
	uow       *uow.Manager
	moderator moderation.Moderator
	river.WorkerDefaults[ModerationArgs]
}

func NewModerationWorker(uow *uow.Manager, moderator moderation.Moderator) *ModerationWorker {
	return &ModerationWorker{
		uow:       uow,
		moderator: moderator,
	}
}

// Work keeps the moderation call outside any transaction, because it can take
// minutes and would otherwise hold a database connection open the whole time.
func (w *ModerationWorker) Work(ctx context.Context, job *river.Job[ModerationArgs]) error {
	log.Infof("starting job %v", job.ID)

	err := w.moderate(ctx, job.Args)
	if errors.Is(err, errReportNotPending) {
		log.Infof("skipping job %v: report %s is no longer pending", job.ID, job.Args.ReportId)
		return nil
	}
	if errors.Is(err, moderation.ErrPermanent) {
		log.Errorf("cancelling job %v: %v", job.ID, err)
		return river.JobCancel(err)
	}
	if err != nil {
		return err
	}
	log.Infof("finished job %v", job.ID)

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

	response, err := w.moderator.Moderate(ctx, moderationRequest(reportEntity))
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
			WithConfiguration(func(query *ent.ReportConfigurationQuery) {
				query.WithProvider().WithMcpServers(func(query *ent.MCPServerQuery) {
					query.Where(mcpserver.StatusEQ(mcpserver.StatusActive))
				})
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
	configuration := reportEntity.Edges.Configuration
	if configuration == nil {
		return nil, fmt.Errorf("%w: report %s has no configuration", moderation.ErrPermanent, reportEntity.ID)
	}
	if configuration.Edges.Provider.Status != provider.StatusActive {
		return nil, fmt.Errorf("%w: provider %s is inactive", moderation.ErrPermanent, configuration.Edges.Provider.Name)
	}
	return reportEntity, nil
}

func moderationRequest(reportEntity *ent.Report) moderation.ModerationRequest {
	configuration := reportEntity.Edges.Configuration
	providerEntity := configuration.Edges.Provider
	mcpServers := make([]moderation.MCPServer, len(configuration.Edges.McpServers))
	for i, mcpServer := range configuration.Edges.McpServers {
		mcpServers[i] = moderation.MCPServer{Name: mcpServer.Name, URL: mcpServer.URL}
	}

	return moderation.ModerationRequest{
		Configuration: moderation.ModerationConfiguration{
			Provider: moderation.Provider{
				Kind:    providerEntity.Kind,
				BaseURL: providerEntity.BaseURL,
				APIKey:  providerEntity.APIKey,
			},
			Model:             configuration.Model,
			Effort:            configuration.Effort,
			SystemPrompt:      configuration.SystemPrompt,
			MaxSteps:          configuration.MaxSteps,
			MCPServers:        mcpServers,
			ExtraReviewSchema: configuration.ExtraReviewSchema,
		},
		Payload: reportEntity.Payload,
	}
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

		create := client.Review.Create().
			SetReportID(reportEntity.ID).
			SetReportSummary(response.ReportSummary).
			SetReviewSummary(response.ReviewSummary).
			SetStatus(response.Verdict)
		if response.Extra != nil {
			create.SetExtra(response.Extra)
		}
		_, err = create.Save(ctx)
		if err != nil {
			return fmt.Errorf("creating review for report %s: %w", reportEntity.ID, err)
		}
		return nil
	})
}
