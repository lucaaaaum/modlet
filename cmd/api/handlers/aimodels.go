package handlers

import (
	"context"
	"modlet/ent/aimodel"
	"modlet/internal/application/ai"
	"modlet/internal/application/uow"

	"github.com/gin-gonic/gin"
)

type AIModelHandler struct {
	uow *uow.Manager
}

func NewAIModelHandler(uow *uow.Manager) *AIModelHandler {
	return &AIModelHandler{
		uow: uow,
	}
}

func (h *AIModelHandler) MapEndpoints(group *gin.RouterGroup) {
	models := group.Group("models")
	read, write := newReadWriteRouters(models, h.uow)
	post(write, "/", h.AddAIModel)
	get(read, "/", h.ListAIModels)
}

type AddAIModelRequest struct {
	Provider    aimodel.Provider `json:"provider" binding:"required"`
	Model       string           `json:"model" binding:"required"`
	Version     int              `json:"version"`
	Name        string           `json:"name" binding:"required"`
	Description string           `json:"description"`
	URL         string           `json:"url"`
	SupportsMcp bool             `json:"supports_mcp"`
	Status      aimodel.Status   `json:"status"`
}

// AddAIModel godoc
// @Summary Add a new AI model
// @Description Registers a new AI model in the system to be used by the agent.
// @Tags models
// @Accept json
// @Produce json
// @Param report body AddAIModelRequest true "AI model information to register"
// @Success 201 {object} ai.AIModelDto
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ai/models [post]
func (h *AIModelHandler) AddAIModel(ctx context.Context, request *AddAIModelRequest) (*ai.AIModelDto, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	newAIModel, err := client.AIModel.Create().
		SetProvider(request.Provider).
		SetModel(request.Model).
		SetVersion(request.Version).
		SetName(request.Name).
		SetDescription(request.Description).
		SetURL(request.URL).
		SetSupportsMcp(request.SupportsMcp).
		SetStatus(request.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return ai.ToAIModelDto(newAIModel), nil
}

// ListAIModels godoc
// @Summary List all AI Models
// @Description Lists all AI Models registered in the system.
// @Tags models
// @Accept json
// @Produce json
// @Param limit query int false "Maximum number of items to return" default(20) minimum(1) maximum(100)
// @Param offset query int false "Number of items to skip" default(0) minimum(0)
// @Success 200 {object} PageResponse[ai.AIModelDto]
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ai/models [get]
func (h *AIModelHandler) ListAIModels(ctx context.Context, request *PageRequest) (*PageResponse[*ai.AIModelDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.AIModel.Query()
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	aiModels, err := query.
		Order(aimodel.ByID()).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	aiModelDtos := make([]*ai.AIModelDto, len(aiModels))
	for i, aiModel := range aiModels {
		aiModelDtos[i] = ai.ToAIModelDto(aiModel)
	}
	return &PageResponse[*ai.AIModelDto]{
		TotalCount: totalCount,
		Items:      aiModelDtos,
	}, nil
}
