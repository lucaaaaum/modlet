package handlers

import (
	"context"
	"modlet/ent/aimodel"
	"modlet/internal/application/ai"
	"modlet/internal/application/uow"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type AIModelHandler struct {
	uow *uow.Manager
}

func NewAIModelHandler(uow *uow.Manager) *AIModelHandler {
	return &AIModelHandler{
		uow: uow,
	}
}

func (h *AIModelHandler) MapEndpoints(api huma.API) {
	models := huma.NewGroup(api, "/models")
	models.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Models")
	})
	read, write := newReadWriteRouters(models, h.uow)
	post(write, "", h.AddAIModel, func(o *huma.Operation) {
		o.Summary = "Add a new AI model"
		o.Description = "Registers a new AI model in the system to be used by the agent."
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "", h.ListAIModels, func(o *huma.Operation) {
		o.Summary = "List all AI models"
		o.Description = "Lists all AI models registered in the system."
	})
}

type AddAIModelRequest struct {
	Body struct {
		Provider    aimodel.Provider `json:"provider" enum:"openai,anthropic,google,ollama,custom" doc:"Provider that serves the model"`
		Model       string           `json:"model" minLength:"1" maxLength:"100" doc:"Model identifier as the provider knows it, e.g. gpt-4o or llama3.1"`
		Version     int              `json:"version,omitempty" default:"1" minimum:"1" doc:"Version of this model configuration"`
		Name        string           `json:"name" minLength:"1" maxLength:"100" doc:"Human-readable name of the model configuration"`
		Description string           `json:"description,omitempty" maxLength:"500" doc:"Free-text description of the model configuration"`
		URL         string           `json:"url,omitempty" maxLength:"200" doc:"Base URL of the provider, when it is not the default one"`
		SupportsMcp bool             `json:"supports_mcp,omitempty" doc:"Whether the model can call tools from MCP servers"`
		Status      aimodel.Status   `json:"status,omitempty" enum:"active,inactive" default:"active" doc:"Inactive models are rejected when moderating"`
	}
}

type AIModelResponse struct {
	Body *ai.AIModelDto
}

func (h *AIModelHandler) AddAIModel(ctx context.Context, request *AddAIModelRequest) (*AIModelResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	newAIModel, err := client.AIModel.Create().
		SetProvider(request.Body.Provider).
		SetModel(request.Body.Model).
		SetVersion(request.Body.Version).
		SetName(request.Body.Name).
		SetDescription(request.Body.Description).
		SetURL(request.Body.URL).
		SetSupportsMcp(request.Body.SupportsMcp).
		SetStatus(request.Body.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return &AIModelResponse{Body: ai.ToAIModelDto(newAIModel)}, nil
}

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
		Body: PageBody[*ai.AIModelDto]{
			TotalCount: totalCount,
			Items:      aiModelDtos,
		},
	}, nil
}
