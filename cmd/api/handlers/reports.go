package handlers

import (
	"context"
	"encoding/json"
	"modlet/cmd/api/workers"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/internal/application/moderation"
	"modlet/internal/application/uow"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

type ReportHandler struct {
	uow         *uow.Manager
	riverClient *river.Client[pgx.Tx]
}

func NewReportHandler(uow *uow.Manager, riverClient *river.Client[pgx.Tx]) *ReportHandler {
	return &ReportHandler{
		uow:         uow,
		riverClient: riverClient,
	}
}

func (h *ReportHandler) MapEndpoints(api huma.API) {
	reports := huma.NewGroup(api, "/reports")
	reports.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Reports")
	})
	read, write := newReadWriteRouters(reports, h.uow)
	post(write, "", h.RegisterReport, func(o *huma.Operation) {
		o.Summary = "Register a new report"
		o.Description = "Registers a new report and queues it for moderation."
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "/{id}", h.GetReportById, func(o *huma.Operation) {
		o.Summary = "Get a report by ID"
		o.Description = "Retrieves a report by its unique identifier."
	})
}

type RegisterReportRequest struct {
	Body struct {
		ModelId    uuid.UUID       `json:"model_id" doc:"AI model that moderates the report"`
		MCPServers []uuid.UUID     `json:"mcp_servers,omitempty" doc:"MCP servers the agent may consult while moderating"`
		Payload    json.RawMessage `json:"payload" doc:"Reported content, in any JSON shape the client platform uses"`
	}
}

type ReportResponse struct {
	Body *moderation.ReportDto
}

func (h *ReportHandler) RegisterReport(ctx context.Context, request *RegisterReportRequest) (*ReportResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	newReport, err := client.Report.Create().
		SetPayload(request.Body.Payload).
		SetAiModelID(request.Body.ModelId).
		AddMcpServerIDs(request.Body.MCPServers...).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	// The River client runs on its own pgx pool, outside this transaction, so
	// the job is only enqueued once the report is committed and visible to the
	// worker.
	err = uow.OnCommit(ctx, func(ctx context.Context) error {
		_, err := h.riverClient.Insert(ctx, workers.ModerationArgs{
			ReportId:  newReport.ID,
			AIModelId: request.Body.ModelId,
		}, nil)
		return err
	})
	if err != nil {
		return nil, err
	}

	reportEntity, err := queryReport(client, newReport.ID).Only(ctx)
	if err != nil {
		return nil, err
	}

	return &ReportResponse{Body: moderation.FromEntity(reportEntity)}, nil
}

func queryReport(client *ent.Client, id uuid.UUID) *ent.ReportQuery {
	return client.Report.
		Query().
		Where(report.ID(id)).
		WithCategory().
		WithAiModel()
}

type GetReportByIdRequest struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the report (UUIDv7)"`
}

func (h *ReportHandler) GetReportById(ctx context.Context, request *GetReportByIdRequest) (*ReportResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	reportEntity, err := queryReport(client, request.Id).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Report not found")
	}
	if err != nil {
		return nil, err
	}

	return &ReportResponse{Body: moderation.FromEntity(reportEntity)}, nil
}
