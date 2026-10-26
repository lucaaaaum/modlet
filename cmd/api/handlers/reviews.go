package handlers

import (
	"context"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/ent/review"
	"modlet/internal/application/moderation"
	"modlet/internal/application/uow"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ReviewHandler struct {
	uow *uow.Manager
}

func NewReviewHandler(uow *uow.Manager) *ReviewHandler {
	return &ReviewHandler{
		uow: uow,
	}
}

func (h *ReviewHandler) MapEndpoints(engine *gin.Engine) {
	reviews := engine.Group("reviews")
	read, _ := newReadWriteRouters(reviews, h.uow)
	get(read, "/", h.ListReviews)
	get(read, "/:id", h.GetReviewById)
}

type ListReviewsRequest struct {
	PageRequest
	ReportId uuid.UUID `form:"report_id,parser=encoding.TextUnmarshaler"`
}

// ListReviews godoc
// @Summary List all reviews
// @Description Lists all reviews registered in the system, optionally filtered by report.
// @Tags reviews
// @Accept json
// @Produce json
// @Param report_id query string false "Filter reviews by report ID"
// @Param limit query int false "Maximum number of items to return" default(20) minimum(1) maximum(100)
// @Param offset query int false "Number of items to skip" default(0) minimum(0)
// @Success 200 {object} PageResponse[moderation.ReviewDto]
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /reviews [get]
func (h *ReviewHandler) ListReviews(ctx context.Context, request *ListReviewsRequest) (*PageResponse[*moderation.ReviewDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.Review.Query()
	if request.ReportId != uuid.Nil {
		query = query.Where(review.HasReportWith(report.ID(request.ReportId)))
	}

	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	reviews, err := query.
		WithReport().
		WithAiModel().
		Order(review.ByID()).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	reviewDtos := make([]*moderation.ReviewDto, len(reviews))
	for i, reviewEntity := range reviews {
		reviewDtos[i] = moderation.FromReviewEntity(reviewEntity)
	}
	return &PageResponse[*moderation.ReviewDto]{
		TotalCount: totalCount,
		Items:      reviewDtos,
	}, nil
}

type GetReviewByIdRequest struct {
	Id uuid.UUID `uri:"id,parser=encoding.TextUnmarshaler"`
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
func (h *ReviewHandler) GetReviewById(ctx context.Context, request *GetReviewByIdRequest) (*moderation.ReviewDto, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	reviewEntity, err := client.Review.
		Query().
		Where(review.ID(request.Id)).
		WithReport().
		WithAiModel().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, notFound("review not found")
	}
	if err != nil {
		return nil, err
	}

	return moderation.FromReviewEntity(reviewEntity), nil
}
