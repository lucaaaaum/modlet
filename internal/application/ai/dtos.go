package ai

import (
	"modlet/ent"
	"modlet/ent/mcpserver"
	"modlet/ent/profile"
	"modlet/ent/provider"
	domainai "modlet/internal/domain/ai"
	"time"

	"github.com/google/uuid"
)

type McpServerDto struct {
	Id          uuid.UUID        `json:"id" doc:"Unique identifier of the MCP server (UUIDv7)"`
	Name        string           `json:"name" doc:"Unique name of the MCP server"`
	Description string           `json:"description,omitempty" doc:"Free-text description of the MCP server"`
	URL         string           `json:"url" doc:"Streamable HTTP endpoint of the MCP server"`
	Status      mcpserver.Status `json:"status" enum:"active,inactive" doc:"Whether the server is offered to the agent"`
	CreatedAt   time.Time        `json:"created_at" doc:"When the server was registered (RFC 3339, UTC)"`
}

func ToMCPServerDto(m *ent.MCPServer) *McpServerDto {
	return &McpServerDto{
		Id:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		URL:         m.URL,
		Status:      m.Status,
		CreatedAt:   m.CreatedAt,
	}
}

type ProviderDto struct {
	Id          uuid.UUID             `json:"id" doc:"Unique identifier of the provider (UUIDv7)"`
	Name        string                `json:"name" doc:"Unique name of the provider, used as the prefix of model references"`
	Kind        domainai.ProviderKind `json:"kind" enum:"openai,anthropic,google,openrouter,openai_compat,ollama" doc:"API the provider speaks"`
	Description string                `json:"description,omitempty" doc:"Free-text description of the provider"`
	BaseURL     string                `json:"base_url,omitempty" doc:"Endpoint of the provider, when it is not the default one"`
	HasAPIKey   bool                  `json:"has_api_key" doc:"Whether an API key is configured; the key itself is never returned"`
	Status      provider.Status       `json:"status" enum:"active,inactive" doc:"Inactive providers are rejected when moderating"`
	CreatedAt   time.Time             `json:"created_at" doc:"When the provider was registered (RFC 3339, UTC)"`
	UpdatedAt   time.Time             `json:"updated_at" doc:"When the provider was last changed (RFC 3339, UTC)"`
}

func ToProviderDto(entity *ent.Provider) *ProviderDto {
	return &ProviderDto{
		Id:          entity.ID,
		Name:        entity.Name,
		Kind:        entity.Kind,
		Description: entity.Description,
		BaseURL:     entity.BaseURL,
		HasAPIKey:   entity.APIKey != "",
		Status:      entity.Status,
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}
}

type ProfileDto struct {
	Id           uuid.UUID        `json:"id" doc:"Unique identifier of the profile (UUIDv7)"`
	Name         string           `json:"name" doc:"Unique name of the profile, used when registering reports"`
	Description  string           `json:"description,omitempty" doc:"Free-text description of the profile"`
	Model        string           `json:"model" doc:"Model the profile moderates with, as \"provider/model\""`
	Effort       *domainai.Effort `json:"effort,omitempty" enum:"none,minimal,low,medium,high,xhigh,max" doc:"Reasoning effort requested for the model; absent means the provider's default"`
	SystemPrompt string           `json:"system_prompt,omitempty" doc:"Instructions given to the model; absent means the built-in moderation prompt"`
	MaxSteps     int              `json:"max_steps" doc:"Maximum number of agent steps (model calls) per moderation"`
	McpServers   []uuid.UUID      `json:"mcp_servers" doc:"MCP servers the agent may consult while moderating"`
	Status       profile.Status   `json:"status" enum:"active,inactive" doc:"Inactive profiles can't be used for new reports"`
	CreatedAt    time.Time        `json:"created_at" doc:"When the profile was registered (RFC 3339, UTC)"`
	UpdatedAt    time.Time        `json:"updated_at" doc:"When the profile was last changed (RFC 3339, UTC)"`
}

func ToProfileDto(entity *ent.Profile) *ProfileDto {
	dto := &ProfileDto{
		Id:           entity.ID,
		Name:         entity.Name,
		Description:  entity.Description,
		Model:        entity.Model,
		Effort:       entity.Effort,
		SystemPrompt: entity.SystemPrompt,
		MaxSteps:     entity.MaxSteps,
		McpServers:   make([]uuid.UUID, len(entity.Edges.McpServers)),
		Status:       entity.Status,
		CreatedAt:    entity.CreatedAt,
		UpdatedAt:    entity.UpdatedAt,
	}
	if entity.Edges.Provider != nil {
		dto.Model = domainai.ModelRef{Provider: entity.Edges.Provider.Name, Model: entity.Model}.String()
	}
	for i, mcpServer := range entity.Edges.McpServers {
		dto.McpServers[i] = mcpServer.ID
	}
	return dto
}
