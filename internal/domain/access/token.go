package access

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"
)

// TokenPrefix starts every token, so a leaked one is recognizable in a log or
// a repository.
const TokenPrefix = "modlet_"

// Token is a freshly issued API token. Its Secret is shown to its owner once;
// only the Hash is kept, so a leaked store yields no usable token.
type Token struct {
	Secret string
	Hash   []byte
}

// NewToken draws 256 random bits, which no one can guess, so a fast hash is
// enough to keep them: a slow one, as passwords need, would only delay every
// request.
func NewToken() Token {
	random := make([]byte, 32)
	rand.Read(random)
	secret := TokenPrefix + base64.RawURLEncoding.EncodeToString(random)
	return Token{Secret: secret, Hash: HashToken(secret)}
}

func HashToken(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

// MaxExpirationDays bounds a token's lifetime; a longer one is what Never is for.
const MaxExpirationDays = 3650

// Expiration is how long a new token lasts: InDays days, or forever when Never
// is set. Exactly one of them must be given, so no token lasts forever by
// accident.
type Expiration struct {
	InDays int
	Never  bool
}

func (e Expiration) Validate() error {
	if e.Never == (e.InDays != 0) {
		return errors.New("a token expires either after a number of days or never, and exactly one of them must be chosen")
	}
	if !e.Never && (e.InDays < 1 || e.InDays > MaxExpirationDays) {
		return fmt.Errorf("a token expires in 1 to %d days", MaxExpirationDays)
	}
	return nil
}

// ExpiresAt is nil for a token that never expires.
func (e Expiration) ExpiresAt(issuedAt time.Time) *time.Time {
	if e.Never {
		return nil
	}
	expiresAt := issuedAt.AddDate(0, 0, e.InDays)
	return &expiresAt
}
