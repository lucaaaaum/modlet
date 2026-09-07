package handlers

import (
	"modlet/ent"
	"modlet/ent/report"
	"modlet/ent/review"
	"modlet/internal/application/moderation"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ReviewHandler struct {
	client *ent.Client
}

func NewReviewHandler(client *ent.Client) *ReviewHandler {
	return &ReviewHandler{
		client: client,
	}
}

// GetReviewById godoc
// @Summary Get a review by ID
// @Description Retrieves a review by its unique identifier.
// @Tags reviews
// @Accept json
// @Produce json
// @Param id path string true "Review ID"
// @Success 200 {object} moderation.ReviewDto
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /reviews/{id} [get]
func (h *ReviewHandler) HandleGetReviewById(ctx *gin.Context) {
	idString := ctx.Param("id")
	parsedId, err := uuid.Parse(idString)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "invalid review ID"})
		return
	}

	reviewEntity, err := h.client.Review.
		Query().
		Where(review.ID(parsedId)).
		WithReport().
		WithAiModel().
		Only(ctx)

	if ent.IsNotFound(err) {
		ctx.JSON(404, gin.H{"error": "review not found"})
		return
	}
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, moderation.FromReviewEntity(reviewEntity))
}

// ListReviews godoc
// @Summary List all reviews
// @Description Lists all reviews registered in the system, optionally filtered by report.
// @Tags reviews
// @Accept json
// @Produce json
// @Param report_id query string false "Filter reviews by report ID"
// @Success 200 {object} []moderation.ReviewDto
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /reviews [get]
func (h *ReviewHandler) HandleListReviews(ctx *gin.Context) {
	query := h.client.Review.Query().WithReport().WithAiModel()

	if reportIdString := ctx.Query("report_id"); reportIdString != "" {
		reportId, err := uuid.Parse(reportIdString)
		if err != nil {
			ctx.JSON(400, gin.H{"error": "invalid report ID"})
			return
		}
		query = query.Where(review.HasReportWith(report.ID(reportId)))
	}

	reviews := query.AllX(ctx)
	reviewDtos := make([]*moderation.ReviewDto, len(reviews))
	for i, reviewEntity := range reviews {
		reviewDtos[i] = moderation.FromReviewEntity(reviewEntity)
	}

	ctx.JSON(200, reviewDtos)
}
