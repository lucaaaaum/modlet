package access

import (
	"context"
	"modlet/ent"
	"modlet/ent/token"
	domainaccess "modlet/internal/domain/access"
	"time"
)

// IssueToken stores a new token and returns it with its secret, the only time
// the secret is available.
func IssueToken(ctx context.Context, client *ent.Client, name string, expiration domainaccess.Expiration) (*ent.Token, string, error) {
	if err := expiration.Validate(); err != nil {
		return nil, "", err
	}
	newToken := domainaccess.NewToken()
	entity, err := client.Token.Create().
		SetName(name).
		SetTokenHash(newToken.Hash).
		SetNillableExpiresAt(expiration.ExpiresAt(time.Now().UTC())).
		Save(ctx)
	if err != nil {
		return nil, "", err
	}
	return entity, newToken.Secret, nil
}

// Authenticate reports whether secret belongs to an active token that hasn't
// expired.
func Authenticate(ctx context.Context, client *ent.Client, secret string) (bool, error) {
	return client.Token.Query().
		Where(
			token.TokenHash(domainaccess.HashToken(secret)),
			token.StatusEQ(token.StatusActive),
			token.Or(token.ExpiresAtIsNil(), token.ExpiresAtGT(time.Now())),
		).
		Exist(ctx)
}
