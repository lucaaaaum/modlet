package ai

import (
	"modlet/ent"
	"modlet/ent/mcpserver"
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
