package workers

import (
	"context"
	"fmt"
	"log"
	"modlet/ent"
	"modlet/ent/aimodel"
	"modlet/ent/report"
	"modlet/internal/application/uow"
	"modlet/internal/domain/moderation"
	"modlet/internal/infrastructure/config"
	fantasymoderator "modlet/internal/infrastructure/fantasy"
	"net/http"
	"strings"
	"time"

	"charm.land/fantasy"
	fantasyopenai "charm.land/fantasy/providers/openai"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
)

type ModerationArgs struct {
	ReportId  uuid.UUID `json:"report_id" binding:"required"`
	AIModelId uuid.UUID `json:"ai_model_id" binding:"required"`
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

	reportEntity, model, err := w.load(ctx, job.Args)
	if err != nil {
		return err
	}

	provider, err := w.buildProvider(model)
	if err != nil {
		return err
	}

	moderator := fantasymoderator.NewFantasyModerator(provider, model.Model, nil)

	response, err := moderator.Moderate(ctx, moderation.ModerationRequest{
		Payload: reportEntity.Payload,
	})
	if err != nil {
		return fmt.Errorf("moderating report %s: %w", reportEntity.ID, err)
	}

	if err := w.persist(ctx, reportEntity, model, response); err != nil {
		log.Printf("error persisting review for report %s: %v\n", reportEntity.ID, err)
		return err
	}
	log.Printf("finished job %v with args: %+v\n", job.ID, job.Args)

	return nil
}

func (w *ModerationWorker) load(ctx context.Context, args ModerationArgs) (*ent.Report, *ent.AIModel, error) {
	var reportEntity *ent.Report
	var model *ent.AIModel
	err := w.uow.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		reportEntity, err = client.Report.Query().Where(report.ID(args.ReportId)).Only(ctx)
		if err != nil {
			return fmt.Errorf("loading report %s: %w", args.ReportId, err)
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

func (w *ModerationWorker) buildProvider(model *ent.AIModel) (fantasy.Provider, error) {
	httpClient := &http.Client{Timeout: 5 * time.Minute}

	var provider fantasy.Provider
	var err error
	switch model.Provider {
	case aimodel.ProviderOllama:
		provider, err = fantasyopenai.New(
			fantasyopenai.WithBaseURL(strings.TrimSuffix(w.cfg.OllamaHost, "/")+"/v1"),
			fantasyopenai.WithHTTPClient(httpClient),
		)
	case aimodel.ProviderOpenai:
		apiKey := model.APIKey
		if apiKey == "" {
			apiKey = w.cfg.OpenAIAPIKey
		}
		if apiKey == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY is not configured")
		}
		provider, err = fantasyopenai.New(
			fantasyopenai.WithAPIKey(apiKey),
			fantasyopenai.WithHTTPClient(httpClient),
		)
	default:
		return nil, fmt.Errorf("unsupported AI model provider: %s", model.Provider)
	}
	if err != nil {
		return nil, fmt.Errorf("creating provider for AI model %s: %w", model.ID, err)
	}
	return provider, nil
}

func (w *ModerationWorker) persist(ctx context.Context, reportEntity *ent.Report, model *ent.AIModel, response *moderation.ModerationResponse) error {
	return w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}

		reviewEntity, err := client.Review.Create().
			SetReportID(reportEntity.ID).
			SetAiModelID(model.ID).
			SetReportSummary(response.ReportSummary).
			SetReviewSummary(response.ReviewSummary).
			SetStatus(response.Status).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("creating review for report %s: %w", reportEntity.ID, err)
		}

		if _, err := client.Report.UpdateOneID(reportEntity.ID).
			SetStatus(report.StatusReviewed).
			SetReviewedAt(time.Now().UTC()).
			Save(ctx); err != nil {
			return fmt.Errorf("linking review %s to report %s: %w", reviewEntity.ID, reportEntity.ID, err)
		}
		return nil
	})
}
