package handlers

import (
	"context"
	"fmt"
	"modlet/ent"
	"modlet/ent/group"
	"modlet/ent/token"
	"modlet/internal/application/access"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"net/http"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type TokenHandler struct {
	uow *uow.Manager
}

func NewTokenHandler(uow *uow.Manager) *TokenHandler {
	return &TokenHandler{
		uow: uow,
	}
}

func (h *TokenHandler) MapEndpoints(api huma.API) {
	tokens := huma.NewGroup(api, "/tokens")
	tokens.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Tokens")
	})
	read, write := newReadWriteRouters(tokens, h.uow, domainaccess.ResourceTokens)
	post(write, "", h.IssueToken, func(o *huma.Operation) {
		o.Summary = "Issue a new token"
		o.Description = "Issues an API token. The response is the only time the token is shown: modlet keeps only its hash."
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "", h.ListTokens, func(o *huma.Operation) {
		o.Summary = "List all tokens"
		o.Description = "Lists every token issued, newest first. The tokens themselves are never returned."
	})
	get(read, "/{id}", h.GetTokenById, func(o *huma.Operation) {
		o.Summary = "Get a token by ID"
		o.Description = "Retrieves a token by its unique identifier. The token itself is never returned."
	})
	post(write, "/{id}/revoke", h.RevokeToken, func(o *huma.Operation) {
		o.Summary = "Revoke a token"
		o.Description = "Revokes a token for good: requests with it are rejected from now on, and it can't be reactivated."
	})
}

type IssueTokenRequest struct {
	Body struct {
		Name          string `json:"name" minLength:"1" maxLength:"100" pattern:"^[a-z0-9][a-z0-9_-]*$" doc:"Unique name of the token, telling whom it is issued to"`
		ExpiresInDays int    `json:"expires_in_days,omitempty" minimum:"1" maximum:"3650" doc:"Days until the token expires, such as 30, 60 or 90. Required unless never_expires is set"`
		NeverExpires  bool   `json:"never_expires,omitempty" doc:"Issues a token that never expires. Can't be combined with expires_in_days"`
		Group         string `json:"group" minLength:"1" maxLength:"100" doc:"Name of the permission group the token belongs to, such as administrator, moderation, read or maintenance. The requesting token must have every permission the group grants"`
	}
}

type IssuedTokenResponse struct {
	Body *access.IssuedTokenDto
}

func (h *TokenHandler) IssueToken(ctx context.Context, request *IssueTokenRequest) (*IssuedTokenResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	expiration := domainaccess.Expiration{InDays: request.Body.ExpiresInDays, Never: request.Body.NeverExpires}
	if err := expiration.Validate(); err != nil {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	groupEntity, err := client.Group.Query().Where(group.Name(request.Body.Group)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("no group is named %q", request.Body.Group))
	}
	if err != nil {
		return nil, err
	}
	if err := requireCallerCovers(ctx, access.GroupPermissions(groupEntity)); err != nil {
		return nil, err
	}
	tokenEntity, secret, err := access.IssueToken(ctx, client, request.Body.Name, groupEntity, expiration)
	if err != nil {
		return nil, err
	}

	return &IssuedTokenResponse{Body: &access.IssuedTokenDto{TokenDto: *access.ToTokenDto(tokenEntity), Token: secret}}, nil
}

// requireCallerCovers refuses to hand out, or take away, permissions the
// requesting token doesn't have itself: otherwise a token that may manage
// tokens or groups could grant itself everything.
func requireCallerCovers(ctx context.Context, permissions domainaccess.Permissions) error {
	if !access.Caller(ctx).Covers(permissions) {
		return huma.Error403Forbidden("the token's group lacks some of the permissions involved")
	}
	return nil
}

func (h *TokenHandler) ListTokens(ctx context.Context, request *PageRequest) (*PageResponse[*access.TokenDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.Token.Query().WithGroup()
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	tokens, err := query.
		Order(token.ByID(entsql.OrderDesc())).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	tokenDtos := make([]*access.TokenDto, len(tokens))
	for i, tokenEntity := range tokens {
		tokenDtos[i] = access.ToTokenDto(tokenEntity)
	}
	return &PageResponse[*access.TokenDto]{
		Body: PageBody[*access.TokenDto]{
			TotalCount: totalCount,
			Items:      tokenDtos,
		},
	}, nil
}

type TokenByIdRequest struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the token (UUIDv7)"`
}

type TokenResponse struct {
	Body *access.TokenDto
}

func (h *TokenHandler) GetTokenById(ctx context.Context, request *TokenByIdRequest) (*TokenResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	tokenEntity, err := client.Token.Query().Where(token.ID(request.Id)).WithGroup().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Token not found")
	}
	if err != nil {
		return nil, err
	}

	return &TokenResponse{Body: access.ToTokenDto(tokenEntity)}, nil
}

func (h *TokenHandler) RevokeToken(ctx context.Context, request *TokenByIdRequest) (*TokenResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	tokenEntity, err := client.Token.Query().Where(token.ID(request.Id)).WithGroup().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Token not found")
	}
	if err != nil {
		return nil, err
	}
	if err := requireCallerCovers(ctx, access.GroupPermissions(tokenEntity.Edges.Group)); err != nil {
		return nil, err
	}

	revokedToken, err := client.Token.UpdateOneID(request.Id).
		Where(token.StatusEQ(token.StatusActive)).
		SetStatus(token.StatusRevoked).
		SetRevokedAt(time.Now().UTC()).
		Save(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error409Conflict("the token is already revoked")
	}
	if err != nil {
		return nil, err
	}

	revokedToken.Edges.Group = tokenEntity.Edges.Group
	return &TokenResponse{Body: access.ToTokenDto(revokedToken)}, nil
}
