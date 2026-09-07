package workers

import (
	"context"
	"fmt"
	"log"
	"modlet/ent"
	"modlet/ent/aimodel"
	"modlet/ent/report"
	"modlet/internal/domain/moderation"
	"modlet/internal/infrastructure/config"
	"modlet/internal/infrastructure/ollama"
	"modlet/internal/infrastructure/openai"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/ollama/ollama/api"
	openaisdk "github.com/openai/openai-go/v3"
	openaisdkOption "github.com/openai/openai-go/v3/option"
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
	client *ent.Client
	cfg    config.Config
	river.WorkerDefaults[ModerationArgs]
}

func NewModerationWorker(client *ent.Client, cfg config.Config) *ModerationWorker {
	return &ModerationWorker{
		client: client,
		cfg:    cfg,
	}
}

func (w *ModerationWorker) Work(ctx context.Context, job *river.Job[ModerationArgs]) error {
	fmt.Printf("starting job %v with args: %+v\n", job.ID, job.Args)

	reportEntity := w.client.Report.Query().Where(report.ID(job.Args.ReportId)).OnlyX(ctx)
	if reportEntity == nil {
		return fmt.Errorf("report %s not found", job.Args.ReportId)
	}
	model := w.client.AIModel.Query().Where(aimodel.ID(job.Args.AIModelId)).OnlyX(ctx)
	if model == nil {
		return fmt.Errorf("AI model %s not found", job.Args.AIModelId)
	}
	if model.Status == aimodel.StatusInactive {
		return fmt.Errorf("AI model %s is inactive", job.Args.AIModelId)
	}

	var moderator moderation.Moderator
	if model.Provider == aimodel.ProviderOllama {
		ollamaUrl, err := url.Parse(w.cfg.OllamaHost)
		if err != nil {
			return fmt.Errorf("parsing ollama url: %w", err)
		}
		ollamaHttpClient := &http.Client{
			Timeout: 5 * time.Minute,
		}
		ollamaClient := api.NewClient(ollamaUrl, ollamaHttpClient)
		moderator = ollama.NewOllamaModerator(*ollamaClient, model.Model)
	} else if model.Provider == aimodel.ProviderOpenai {
		if w.cfg.OpenAIAPIKey == "" {
			return fmt.Errorf("OPENAI_API_KEY is not configured")
		}
		client := openaisdk.NewClient(openaisdkOption.WithAPIKey(w.cfg.OpenAIAPIKey))
		moderator = openai.NewOpenAIModerator(client, model.Model)
	} else {
		return fmt.Errorf("unsupported AI model provider: %s", model.Provider)
	}

	response, err := moderator.Moderate(ctx, moderation.ModerationRequest{
		Payload: reportEntity.Payload,
	})
	if err != nil {
		return fmt.Errorf("moderating report %s: %w", reportEntity.ID, err)
	}

	reviewEntity, err := w.client.Review.Create().
		SetReportID(reportEntity.ID).
		SetAiModelID(model.ID).
		SetReportSummary(response.ReportSummary).
		SetReviewSummary(response.ReviewSummary).
		SetStatus(response.Status).
		Save(ctx)
	if err != nil {
		log.Printf("error creating review for report %s: %v\n", reportEntity.ID, err)
		return fmt.Errorf("creating review for report %s: %w", reportEntity.ID, err)
	}

	if _, err := reportEntity.Update().
		SetStatus(report.StatusReviewed).
		SetReviewedAt(time.Now().UTC()).
		Save(ctx); err != nil {
		return fmt.Errorf("linking review %s to report %s: %w", reviewEntity.ID, reportEntity.ID, err)
	}
	log.Printf("finished job %v with args: %+v\n", job.ID, job.Args)

	return nil
}
