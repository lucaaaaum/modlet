package moderation

import (
	"encoding/json"

	"github.com/google/uuid"
)

type RegisterReportCommand struct {
	SourceId  uuid.UUID       `json:"source_id" binding:"required"`
	SourceRef string          `json:"source_ref" binding:"required"`
	Payload   json.RawMessage `json:"payload" binding:"required"`
}
