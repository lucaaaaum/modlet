package ai

import (
	"modlet/ent"
	"modlet/ent/aimodel"
	"modlet/ent/mcpserver"
	"time"

	"github.com/google/uuid"
)

type AIModelDto struct {
	Id          uuid.UUID        `json:"id" doc:"Unique identifier of the AI model (UUIDv7)"`
	Provider    aimodel.Provider `json:"provider" enum:"openai,anthropic,google,ollama,custom" doc:"Provider that serves the model"`
	Model       string           `json:"model" doc:"Model identifier as the provider knows it, e.g. gpt-4o or llama3.1"`
	Version     int              `json:"version" doc:"Version of this model configuration"`
	Name        string           `json:"name" doc:"Human-readable name of the model configuration"`
	Description string           `json:"description,omitempty" doc:"Free-text description of the model configuration"`
	URL         string           `json:"url,omitempty" doc:"Base URL of the provider, when it is not the default one"`
	SupportsMcp bool             `json:"supports_mcp" doc:"Whether the model can call tools from MCP servers"`
	Status      aimodel.Status   `json:"status" enum:"active,inactive" doc:"Inactive models are rejected when moderating"`
	CreatedAt   time.Time        `json:"created_at" doc:"When the model was registered (RFC 3339, UTC)"`
}

func ToAIModelDto(entity *ent.AIModel) *AIModelDto {
	return &AIModelDto{
		Id:          entity.ID,
		Provider:    entity.Provider,
		Model:       entity.Model,
		Version:     entity.Version,
		Name:        entity.Name,
		Description: entity.Description,
		URL:         entity.URL,
		SupportsMcp: entity.SupportsMcp,
		Status:      entity.Status,
		CreatedAt:   entity.CreatedAt,
	}
}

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
