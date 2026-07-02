package handlers

import (
	"encoding/json"
	"modlet/ent"
	application "modlet/internal/application/moderation/report"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RegisterReportRequest struct {
	ModelId    uuid.UUID       `json:"model_id" binding:"required"`
	MCPServers []uuid.UUID     `json:"mcp_servers" binding:"required"`
	Payload    json.RawMessage `json:"payload" binding:"required" swaggertype:"object"`
}

type ReportHandler struct {
	client *ent.Client
}

func NewReportHandler(client *ent.Client) *ReportHandler {
	return &ReportHandler{
		client: client,
	}
}

// RegisterReport godoc
// @Summary Register a new report
// @Description Registers a new report in the system.
// @Tags reports
// @Accept json
// @Produce json
// @Param report body RegisterReportRequest true "Report to register"
// @Success 201 {object} report.ReportDto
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
		SetAiModelID(request.ModelId).
		SetPayload(request.Payload).
		AddMcpServerIDs(request.MCPServers...).
		Save(ctx)

	if err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(201, application.FromEntity(newReport))
}

// GetReportById godoc
// @Summary Get a report by ID
// @Description Retrieves a report by its unique identifier.
// @Tags reports
// @Accept json
// @Produce json
// @Param id path string true "Report ID"
// @Success 200 {object} report.ReportDto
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

	reportEntity := h.client.Report.GetX(ctx, parsedId)

	if reportEntity == nil {
		ctx.JSON(404, gin.H{"error": "report not found"})
		return
	}

	ctx.JSON(200, application.FromEntity(reportEntity))
}
