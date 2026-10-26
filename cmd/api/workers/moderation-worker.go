package workers

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"modlet/ent"
	"modlet/ent/aimodel"
	"modlet/ent/mcpserver"
	"modlet/ent/report"
	"modlet/internal/application/uow"
	"modlet/internal/domain/ai"
	"modlet/internal/domain/moderation"
	"modlet/internal/infrastructure/config"
	fantasymoderator "modlet/internal/infrastructure/fantasy"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
)

type ModerationArgs struct {
	ReportId  uuid.UUID `json:"report_id"`
	AIModelId uuid.UUID `json:"ai_model_id"`
}

func (ModerationArgs) Kind() string {
	return "moderation"
}

type ModerationWorker struct {
	uow *uow.Manager
	cfg config.Config
	river.WorkerDefaults[ModerationArgs]
}

func NewModerationWorker(uow *uow.Manager, cfg config.Config) *ModerationWorker {
	return &ModerationWorker{
		uow: uow,
		cfg: cfg,
	}
}

// Work keeps the moderation call outside any transaction, because it can take
// minutes and would otherwise hold a database connection open the whole time.
func (w *ModerationWorker) Work(ctx context.Context, job *river.Job[ModerationArgs]) error {
	fmt.Printf("starting job %v with args: %+v\n", job.ID, job.Args)

	err := w.moderate(ctx, job.Args)
	if errors.Is(err, errReportNotPending) {
		log.Printf("skipping job %v: report %s is no longer pending\n", job.ID, job.Args.ReportId)
		return nil
	}
	if err != nil {
		return err
	}
	log.Printf("finished job %v with args: %+v\n", job.ID, job.Args)

	return nil
}

// errReportNotPending marks a job whose report was already handled, which
// happens when River retries a job whose review was committed before the job
// itself could be marked as completed.
var errReportNotPending = errors.New("report is no longer pending")

func (w *ModerationWorker) moderate(ctx context.Context, args ModerationArgs) error {
	reportEntity, model, err := w.load(ctx, args)
	if err != nil {
		return err
	}

	providerConfig, err := w.providerConfig(model)
	if err != nil {
		return err
	}

	moderator, err := fantasymoderator.NewFantasyModerator(providerConfig)
	if err != nil {
		return err
	}

	mcpServers := make([]moderation.MCPServer, len(reportEntity.Edges.McpServers))
	for i, mcpServer := range reportEntity.Edges.McpServers {
		mcpServers[i] = moderation.MCPServer{Name: mcpServer.Name, URL: mcpServer.URL}
	}

	response, err := moderator.Moderate(ctx, moderation.ModerationRequest{
		Model:      model.Model,
		MCPServers: mcpServers,
		Payload:    reportEntity.Payload,
	})
	if err != nil {
		return fmt.Errorf("moderating report %s: %w", reportEntity.ID, err)
	}

	return w.persist(ctx, reportEntity, model, response)
}

func (w *ModerationWorker) load(ctx context.Context, args ModerationArgs) (*ent.Report, *ent.AIModel, error) {
	var reportEntity *ent.Report
	var model *ent.AIModel
	err := w.uow.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		reportEntity, err = client.Report.Query().
			Where(report.ID(args.ReportId)).
			WithMcpServers(func(query *ent.MCPServerQuery) {
				query.Where(mcpserver.StatusEQ(mcpserver.StatusActive))
			}).
			Only(ctx)
		if err != nil {
			return fmt.Errorf("loading report %s: %w", args.ReportId, err)
		}
		if reportEntity.Status != report.StatusPending {
			return errReportNotPending
		}
		model, err = client.AIModel.Query().Where(aimodel.ID(args.AIModelId)).Only(ctx)
		if err != nil {
			return fmt.Errorf("loading AI model %s: %w", args.AIModelId, err)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if model.Status == aimodel.StatusInactive {
		return nil, nil, fmt.Errorf("AI model %s is inactive", args.AIModelId)
	}
	return reportEntity, model, nil
}

func (w *ModerationWorker) providerConfig(model *ent.AIModel) (fantasymoderator.ProviderConfig, error) {
	switch model.Provider {
	case aimodel.ProviderOllama:
		return fantasymoderator.ProviderConfig{Kind: ai.ProviderKindOllama, BaseURL: w.cfg.OllamaHost}, nil
	case aimodel.ProviderOpenai:
		apiKey := cmp.Or(model.APIKey, w.cfg.OpenAIAPIKey)
		if apiKey == "" {
			return fantasymoderator.ProviderConfig{}, fmt.Errorf("OPENAI_API_KEY is not configured")
		}
		return fantasymoderator.ProviderConfig{Kind: ai.ProviderKindOpenAI, BaseURL: model.URL, APIKey: apiKey}, nil
	default:
		return fantasymoderator.ProviderConfig{}, fmt.Errorf("unsupported AI model provider: %s", model.Provider)
	}
}

func (w *ModerationWorker) persist(ctx context.Context, reportEntity *ent.Report, model *ent.AIModel, response *moderation.ModerationResponse) error {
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
			SetAiModelID(model.ID).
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
