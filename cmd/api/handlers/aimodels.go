package handlers

import (
	"context"
	"modlet/ent"
	"modlet/ent/aimodel"
	"modlet/internal/application/ai"

	"github.com/gin-gonic/gin"
)

type AIModelHandler struct {
	client *ent.Client
}

func NewAIModelHandler(client *ent.Client) *AIModelHandler {
	return &AIModelHandler{
		client: client,
	}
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
func (h *AIModelHandler) HandleAddAIModel(ctx *gin.Context) {
	var request AddAIModelRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	newAIModel, err := h.client.AIModel.Create().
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
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(201, ai.ToAIModelDto(newAIModel))
}

// ListAIModels godoc
// @Summary List all AI Models
// @Description Lists all AI Models registered in the system.
// @Tags models
// @Accept json
// @Produce json
// @Success 201 {object} []ai.AIModelDto
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ai/models [get]
func (h *AIModelHandler) HandleListAIModels(ctx *gin.Context) {
	aiModels := h.client.AIModel.Query().AllX(ctx)
	aiModelDtos := make([]*ai.AIModelDto, len(aiModels))

	ListHandler(func(ctx context.Context, opts ListOptions) ([]*ai.AIModelDto, int, error) {
		aiModels := h.client.AIModel.
			Query().
			Offset(opts.Page * opts.Limit).
			Limit(opts.Limit).
			AllX(ctx)
		aiModelDtos := make([]*ai.AIModelDto, len(aiModels))
		for i, aiModel := range aiModels {
			aiModelDtos[i] = ai.ToAIModelDto(aiModel)
		}
		return aiModelDtos, len(aiModelDtos), nil
	})

	for i, aiModel := range aiModels {
		aiModelDtos[i] = ai.ToAIModelDto(aiModel)
	}

	ctx.JSON(200, aiModelDtos)
}
