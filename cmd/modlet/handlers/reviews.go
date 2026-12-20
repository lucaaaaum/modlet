package handlers

import (
	"context"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/ent/review"
	"modlet/internal/application/moderation"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"

	"github.com/danielgtaylor/huma/v2"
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

func (h *ReviewHandler) MapEndpoints(api huma.API) {
	reviews := huma.NewGroup(api, "/reviews")
	reviews.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Reviews")
	})
	read, _ := newReadWriteRouters(reviews, h.uow, domainaccess.ResourceReviews)
	get(read, "", h.ListReviews, func(o *huma.Operation) {
		o.Summary = "List all reviews"
		o.Description = "Lists all reviews registered in the system, optionally filtered by report."
	})
	get(read, "/{id}", h.GetReviewById, func(o *huma.Operation) {
		o.Summary = "Get a review by ID"
		o.Description = "Retrieves a review by its unique identifier."
	})
}

type ListReviewsRequest struct {
	PageRequest
	ReportId uuid.UUID `query:"report_id" required:"false" doc:"Only return reviews of this report"`
}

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
		Body: PageBody[*moderation.ReviewDto]{
			TotalCount: totalCount,
			Items:      reviewDtos,
		},
	}, nil
}

type GetReviewByIdRequest struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the review (UUIDv7)"`
}

type ReviewResponse struct {
	Body *moderation.ReviewDto
}

func (h *ReviewHandler) GetReviewById(ctx context.Context, request *GetReviewByIdRequest) (*ReviewResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	reviewEntity, err := client.Review.
		Query().
		Where(review.ID(request.Id)).
		WithReport().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Review not found")
	}
	if err != nil {
		return nil, err
	}

	return &ReviewResponse{Body: moderation.FromReviewEntity(reviewEntity)}, nil
}
