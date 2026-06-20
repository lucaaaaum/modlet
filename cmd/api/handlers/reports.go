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
