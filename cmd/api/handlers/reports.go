package handlers

import (
	"encoding/json"
	application "modlet/internal/application/moderation/report"
	"modlet/internal/domain/moderation/report"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RegisterReportRequest struct {
	SourceId  uuid.UUID       `json:"source_id" binding:"required"`
	SourceRef string          `json:"source_ref" binding:"required"`
	Payload   json.RawMessage `json:"payload" binding:"required" swaggertype:"object"`
}

type ReportHandler struct {
	reportRepository report.ReportRepository
}

func NewReportHandler(reportRepository report.ReportRepository) *ReportHandler {
	return &ReportHandler{
		reportRepository: reportRepository,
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

	newReport, err := report.NewReport(request.SourceId, request.SourceRef, request.Payload)
	if err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := h.reportRepository.AddReport(ctx, newReport); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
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

	reportEntity, err := h.reportRepository.GetReportById(ctx, parsedId)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "failed to retrieve report: " + err.Error()})
		return
	}

	if reportEntity == nil {
		ctx.JSON(404, gin.H{"error": "report not found"})
		return
	}

	ctx.JSON(200, application.FromEntity(reportEntity))
}
