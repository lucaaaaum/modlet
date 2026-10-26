package handlers

import (
	"context"
	"encoding/json"
	"modlet/cmd/api/workers"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/internal/application/moderation"
	"modlet/internal/application/uow"

	"github.com/gin-gonic/gin"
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

func (h *ReportHandler) MapEndpoints(engine *gin.Engine) {
	reports := engine.Group("reports")
	read, write := newReadWriteRouters(reports, h.uow)
	post(write, "/", h.RegisterReport)
	get(read, "/:id", h.GetReportById)
}

type RegisterReportRequest struct {
	ModelId    uuid.UUID       `json:"model_id" binding:"required"`
	MCPServers []uuid.UUID     `json:"mcp_servers"`
	Payload    json.RawMessage `json:"payload" binding:"required" swaggertype:"object"`
}

// RegisterReport godoc
// @Summary Register a new report
// @Description Registers a new report in the system.
// @Tags reports
// @Accept json
// @Produce json
// @Param report body RegisterReportRequest true "Report to register"
// @Success 201 {object} moderation.ReportDto
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /reports [post]
func (h *ReportHandler) RegisterReport(ctx context.Context, request *RegisterReportRequest) (*moderation.ReportDto, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	newReport, err := client.Report.Create().
		SetPayload(request.Payload).
		SetAiModelID(request.ModelId).
		AddMcpServerIDs(request.MCPServers...).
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
			AIModelId: request.ModelId,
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

	return moderation.FromEntity(reportEntity), nil
}

func queryReport(client *ent.Client, id uuid.UUID) *ent.ReportQuery {
	return client.Report.
		Query().
		Where(report.ID(id)).
		WithCategory().
		WithAiModel()
}

type GetReportByIdRequest struct {
	Id uuid.UUID `uri:"id,parser=encoding.TextUnmarshaler"`
}

// GetReportById godoc
// @Summary Get a report by ID
// @Description Retrieves a report by its unique identifier.
// @Tags reports
// @Accept json
// @Produce json
// @Param id path string true "Report ID"
// @Success 200 {object} moderation.ReportDto
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /reports/{id} [get]
func (h *ReportHandler) GetReportById(ctx context.Context, request *GetReportByIdRequest) (*moderation.ReportDto, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	reportEntity, err := queryReport(client, request.Id).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, notFound("report not found")
	}
	if err != nil {
		return nil, err
	}

	return moderation.FromEntity(reportEntity), nil
}
