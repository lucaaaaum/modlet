package access

import (
	"modlet/ent"
	"modlet/ent/token"
	domainaccess "modlet/internal/domain/access"
	"time"

	"github.com/google/uuid"
)

type TokenDto struct {
	Id         uuid.UUID    `json:"id" doc:"Unique identifier of the token (UUIDv7)"`
	Name       string       `json:"name" doc:"Unique name of the token, telling whom it was issued to"`
	Group      string       `json:"group" doc:"Permission group the token belongs to"`
	ExpiresAt  *time.Time   `json:"expires_at,omitempty" doc:"When the token stops working (RFC 3339, UTC); absent for a token that never expires"`
	Status     token.Status `json:"status" enum:"active,revoked" doc:"Revoked tokens are rejected for good"`
	RevokedAt  *time.Time   `json:"revoked_at,omitempty" doc:"When the token was revoked (RFC 3339, UTC)"`
	LastUsedAt *time.Time   `json:"last_used_at,omitempty" doc:"When a request last came with the token, to within about a minute (RFC 3339, UTC); absent for a token never used"`
	CreatedAt  time.Time    `json:"created_at" doc:"When the token was issued (RFC 3339, UTC)"`
	UpdatedAt  time.Time    `json:"updated_at" doc:"When the token was last changed (RFC 3339, UTC)"`
}

// ToTokenDto takes the token with its group loaded.
func ToTokenDto(entity *ent.Token) *TokenDto {
	return &TokenDto{
		Id:         entity.ID,
		Name:       entity.Name,
		Group:      entity.Edges.Group.Name,
		ExpiresAt:  entity.ExpiresAt,
		Status:     entity.Status,
		RevokedAt:  entity.RevokedAt,
		LastUsedAt: entity.LastUsedAt,
		CreatedAt:  entity.CreatedAt,
		UpdatedAt:  entity.UpdatedAt,
	}
}

type IssuedTokenDto struct {
	TokenDto
	Token string `json:"token" doc:"The token to send as \"Authorization: Bearer <token>\". It is shown only now: store it, since modlet keeps only its hash"`
}

type GroupDto struct {
	Id          uuid.UUID                `json:"id" doc:"Unique identifier of the group (UUIDv7)"`
	Name        string                   `json:"name" doc:"Unique name of the group"`
	Description string                   `json:"description,omitempty" doc:"Free-text description of the group"`
	Permissions domainaccess.Permissions `json:"permissions" doc:"What the group's tokens may do, as resource:action; writing a resource includes reading it"`
	Builtin     bool                     `json:"builtin" doc:"Whether modlet defines the group itself, in which case it can't be changed or deleted"`
	CreatedAt   time.Time                `json:"created_at" doc:"When the group was created (RFC 3339, UTC)"`
	UpdatedAt   time.Time                `json:"updated_at" doc:"When the group was last changed (RFC 3339, UTC)"`
}

func ToGroupDto(entity *ent.Group) *GroupDto {
	permissions := GroupPermissions(entity)
	if permissions == nil {
		permissions = domainaccess.Permissions{}
	}
	return &GroupDto{
		Id:          entity.ID,
		Name:        entity.Name,
		Description: entity.Description,
		Permissions: permissions,
		Builtin:     entity.Builtin,
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}
}
