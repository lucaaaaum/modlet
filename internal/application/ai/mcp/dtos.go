package mcp

import (
	"modlet/ent"
	"modlet/ent/mcpserver"

	"github.com/google/uuid"
)

type McpServerDto struct {
	Id          uuid.UUID        `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	URL         string           `json:"url"`
	Status      mcpserver.Status `json:"status"`
}

func FromEntity(m *ent.MCPServer) *McpServerDto {
	return &McpServerDto{
		Id:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		URL:         m.URL,
		Status:      m.Status,
	}
}
