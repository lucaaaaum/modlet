package handlers

import (
	"context"
	"fmt"
	"modlet/ent"
	"modlet/ent/provider"
	appai "modlet/internal/application/ai"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"modlet/internal/domain/ai"
	"modlet/internal/infrastructure/encryption"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type ProviderHandler struct {
	uow    *uow.Manager
	cipher *encryption.Cipher
}

func NewProviderHandler(uow *uow.Manager, cipher *encryption.Cipher) *ProviderHandler {
	return &ProviderHandler{
		uow:    uow,
		cipher: cipher,
	}
}

func (h *ProviderHandler) MapEndpoints(api huma.API) {
	providers := huma.NewGroup(api, "/providers")
	providers.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Providers")
	})
	read, write := newReadWriteRouters(providers, h.uow, domainaccess.ResourceProviders)
	post(write, "", h.AddProvider, func(o *huma.Operation) {
		o.Summary = "Add a new provider"
		o.Description = "Registers an account on an LLM API. Its name prefixes the model references that use it, as in `openai/gpt-5`."
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "", h.ListProviders, func(o *huma.Operation) {
		o.Summary = "List all providers"
		o.Description = "Lists all providers registered in the system. API keys are never returned."
	})
	patch(write, "/{id}", h.UpdateProvider, func(o *huma.Operation) {
		o.Summary = "Update a provider"
		o.Description = "Changes a provider's endpoint, rotates its API key, or activates or deactivates it. Omitted fields are kept."
	})
}

type AddProviderRequest struct {
	Body struct {
		Name        string          `json:"name" minLength:"1" maxLength:"50" pattern:"^[a-z0-9][a-z0-9_-]*$" doc:"Unique name of the provider, used as the prefix of model references"`
		Kind        ai.ProviderKind `json:"kind" enum:"openai,anthropic,google,openrouter,openai_compat,ollama" doc:"API the provider speaks; ollama and openai_compat use the OpenAI-compatible API"`
		Description string          `json:"description,omitempty" maxLength:"500" doc:"Free-text description of the provider"`
		BaseURL     string          `json:"base_url,omitempty" format:"uri" maxLength:"200" doc:"Endpoint of the provider. Required for openai_compat; for ollama it is the server root and defaults to http://localhost:11434"`
		APIKey      string          `json:"api_key,omitempty" maxLength:"500" doc:"API key of the account. Required for openai, anthropic, google and openrouter"`
	}
}

type ProviderResponse struct {
	Body *appai.ProviderDto
}

func (h *ProviderHandler) AddProvider(ctx context.Context, request *AddProviderRequest) (*ProviderResponse, error) {
	if err := validateProviderAccess(request.Body.Kind, request.Body.BaseURL, request.Body.APIKey != ""); err != nil {
		return nil, err
	}

	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	create := client.Provider.Create().
		SetName(request.Body.Name).
		SetKind(request.Body.Kind).
		SetDescription(request.Body.Description).
		SetBaseURL(request.Body.BaseURL)
	if request.Body.APIKey != "" {
		create.SetEncryptedAPIKey(h.cipher.Seal(request.Body.APIKey))
	}
	newProvider, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}

	return &ProviderResponse{Body: appai.ToProviderDto(newProvider)}, nil
}

func validateProviderAccess(kind ai.ProviderKind, baseURL string, hasAPIKey bool) error {
	switch {
	case kind == ai.ProviderKindOpenAICompat && baseURL == "":
		return huma.Error422UnprocessableEntity("openai_compat providers need a base_url")
	case kind != ai.ProviderKindOpenAICompat && kind != ai.ProviderKindOllama && !hasAPIKey:
		return huma.Error422UnprocessableEntity(fmt.Sprintf("%s providers need an api_key", kind))
	default:
		return nil
	}
}

func (h *ProviderHandler) ListProviders(ctx context.Context, request *PageRequest) (*PageResponse[*appai.ProviderDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.Provider.Query()
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	providers, err := query.
		Order(provider.ByID()).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	providerDtos := make([]*appai.ProviderDto, len(providers))
	for i, providerEntity := range providers {
		providerDtos[i] = appai.ToProviderDto(providerEntity)
	}
	return &PageResponse[*appai.ProviderDto]{
		Body: PageBody[*appai.ProviderDto]{
			TotalCount: totalCount,
			Items:      providerDtos,
		},
	}, nil
}

type UpdateProviderRequest struct {
	Id   uuid.UUID `path:"id" doc:"Unique identifier of the provider (UUIDv7)"`
	Body struct {
		Description *string          `json:"description,omitempty" maxLength:"500" doc:"Free-text description of the provider"`
		BaseURL     *string          `json:"base_url,omitempty" maxLength:"200" doc:"Endpoint of the provider; an empty string restores the default"`
		APIKey      *string          `json:"api_key,omitempty" maxLength:"500" doc:"New API key of the account"`
		Status      *provider.Status `json:"status,omitempty" enum:"active,inactive" doc:"Inactive providers are rejected when moderating"`
	}
}

func (h *ProviderHandler) UpdateProvider(ctx context.Context, request *UpdateProviderRequest) (*ProviderResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	providerEntity, err := client.Provider.Get(ctx, request.Id)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Provider not found")
	}
	if err != nil {
		return nil, err
	}

	update := providerEntity.Update()
	baseURL, hasAPIKey := providerEntity.BaseURL, len(providerEntity.EncryptedAPIKey) > 0
	if request.Body.Description != nil {
		update.SetDescription(*request.Body.Description)
	}
	if request.Body.BaseURL != nil {
		baseURL = *request.Body.BaseURL
		update.SetBaseURL(baseURL)
	}
	if request.Body.APIKey != nil {
		hasAPIKey = *request.Body.APIKey != ""
		if hasAPIKey {
			update.SetEncryptedAPIKey(h.cipher.Seal(*request.Body.APIKey))
		} else {
			update.ClearEncryptedAPIKey()
		}
	}
	if request.Body.Status != nil {
		update.SetStatus(*request.Body.Status)
	}
	if err := validateProviderAccess(providerEntity.Kind, baseURL, hasAPIKey); err != nil {
		return nil, err
	}

	updatedProvider, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}

	return &ProviderResponse{Body: appai.ToProviderDto(updatedProvider)}, nil
}
