package access

import (
	"context"
	"modlet/ent"
	"modlet/ent/token"
	domainaccess "modlet/internal/domain/access"
	"time"
)

// IssueToken stores a new token in groupEntity and returns it, with its group
// loaded, and its secret, the only time the secret is available.
func IssueToken(ctx context.Context, client *ent.Client, name string, groupEntity *ent.Group, expiration domainaccess.Expiration) (*ent.Token, string, error) {
	if err := expiration.Validate(); err != nil {
		return nil, "", err
	}
	newToken := domainaccess.NewToken()
	entity, err := client.Token.Create().
		SetName(name).
		SetTokenHash(newToken.Hash).
		SetNillableExpiresAt(expiration.ExpiresAt(time.Now().UTC())).
		SetGroup(groupEntity).
		Save(ctx)
	if err != nil {
		return nil, "", err
	}
	entity.Edges.Group = groupEntity
	return entity, newToken.Secret, nil
}

// Authenticate returns the permissions of the active, unexpired token secret
// belongs to, and false when there is none.
func Authenticate(ctx context.Context, client *ent.Client, secret string) (domainaccess.Permissions, bool, error) {
	tokenEntity, err := client.Token.Query().
		Where(
			token.TokenHash(domainaccess.HashToken(secret)),
			token.StatusEQ(token.StatusActive),
			token.Or(token.ExpiresAtIsNil(), token.ExpiresAtGT(time.Now())),
		).
		WithGroup().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return GroupPermissions(tokenEntity.Edges.Group), true, nil
}
