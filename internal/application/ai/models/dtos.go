package models

import (
	"modlet/ent"
	"modlet/ent/aimodel"

	"github.com/google/uuid"
)

type AIModelDto struct {
	Id          uuid.UUID        `json:"id"`
	Provider    aimodel.Provider `json:"provider"`
	Model       string           `json:"model"`
	Version     string           `json:"version"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	URL         string           `json:"url"`
	SupportsMcp bool             `json:"supports_mcp"`
	Status      aimodel.Status   `json:"status"`
}

func FromEntity(entity *ent.AIModel) *AIModelDto {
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
