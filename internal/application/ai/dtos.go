package ai

import (
	"modlet/ent"
	"modlet/ent/aimodel"
	"modlet/ent/mcpserver"

	"github.com/google/uuid"
)

type AIModelDto struct {
	Id          uuid.UUID        `json:"id"`
	Provider    aimodel.Provider `json:"provider"`
	Model       string           `json:"model"`
	Version     int              `json:"version"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	URL         string           `json:"url"`
	SupportsMcp bool             `json:"supports_mcp"`
	Status      aimodel.Status   `json:"status"`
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
	}
}

type McpServerDto struct {
	Id          uuid.UUID        `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	URL         string           `json:"url"`
	Status      mcpserver.Status `json:"status"`
}

func ToMCPServerDto(m *ent.MCPServer) *McpServerDto {
	return &McpServerDto{
		Id:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		URL:         m.URL,
		Status:      m.Status,
	}
}
