package access

import (
	"modlet/ent"
	"modlet/ent/token"
	"time"

	"github.com/google/uuid"
)

type TokenDto struct {
	Id        uuid.UUID    `json:"id" doc:"Unique identifier of the token (UUIDv7)"`
	Name      string       `json:"name" doc:"Unique name of the token, telling whom it was issued to"`
	ExpiresAt *time.Time   `json:"expires_at,omitempty" doc:"When the token stops working (RFC 3339, UTC); absent for a token that never expires"`
	Status    token.Status `json:"status" enum:"active,revoked" doc:"Revoked tokens are rejected for good"`
	RevokedAt *time.Time   `json:"revoked_at,omitempty" doc:"When the token was revoked (RFC 3339, UTC)"`
	CreatedAt time.Time    `json:"created_at" doc:"When the token was issued (RFC 3339, UTC)"`
	UpdatedAt time.Time    `json:"updated_at" doc:"When the token was last changed (RFC 3339, UTC)"`
}

func ToTokenDto(entity *ent.Token) *TokenDto {
	return &TokenDto{
		Id:        entity.ID,
		Name:      entity.Name,
		ExpiresAt: entity.ExpiresAt,
		Status:    entity.Status,
		RevokedAt: entity.RevokedAt,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
}

type IssuedTokenDto struct {
	TokenDto
	Token string `json:"token" doc:"The token to send as \"Authorization: Bearer <token>\". It is shown only now: store it, since modlet keeps only its hash"`
}
