package handlers

import (
	"encoding/json"
	"modlet/cmd/api/workers"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/internal/application/moderation"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

type RegisterReportRequest struct {
	ModelId    uuid.UUID       `json:"model_id" binding:"required"`
	MCPServers []uuid.UUID     `json:"mcp_servers" binding:"required"`
	Payload    json.RawMessage `json:"payload" binding:"required" swaggertype:"object"`
}

type ReportHandler struct {
	client      *ent.Client
	riverClient *river.Client[pgx.Tx]
}

func NewReportHandler(client *ent.Client, riverClient *river.Client[pgx.Tx]) *ReportHandler {
	return &ReportHandler{
		client:      client,
		riverClient: riverClient,
	}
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
func (h *ReportHandler) HandleRegisterReport(ctx *gin.Context) {
	var request RegisterReportRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	newReport, err := h.client.Report.Create().
		SetPayload(request.Payload).
		SetAiModelID(request.ModelId).
		AddMcpServerIDs(request.MCPServers...).
		Save(ctx)

	if err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	report := h.client.Report.
		Query().
		Where(report.ID(newReport.ID)).
		WithCategory().
		WithAiModel().
		OnlyX(ctx)

	_, err = h.riverClient.Insert(ctx, workers.ModerationArgs{
		ReportId:  report.ID,
		AIModelId: request.ModelId,
	}, nil)

	if err != nil {
		ctx.JSON(500, gin.H{"error": "failed to enqueue report for moderation"})
		return
	}

	ctx.JSON(201, moderation.FromEntity(report))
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
func (h *ReportHandler) HandleGetRegisterById(ctx *gin.Context) {
	idString := ctx.Param("id")
	parsedId, err := uuid.Parse(idString)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "invalid report ID"})
		return
	}

	reportEntity := h.client.Report.
		Query().
		Where(report.ID(parsedId)).
		WithCategory().
		WithAiModel().
		OnlyX(ctx)

	if reportEntity == nil {
		ctx.JSON(404, gin.H{"error": "report not found"})
		return
	}

	ctx.JSON(200, moderation.FromEntity(reportEntity))
}
