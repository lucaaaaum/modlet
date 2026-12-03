package access

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestNewTokenKeepsOnlyTheHashOfARandomSecret(t *testing.T) {
	first, second := NewToken(), NewToken()

	if !strings.HasPrefix(first.Secret, TokenPrefix) || len(first.Secret) != len(TokenPrefix)+43 {
		t.Errorf("secret = %q, want %q followed by 32 random bytes in base64url", first.Secret, TokenPrefix)
	}
	if first.Secret == second.Secret {
		t.Errorf("two tokens share the secret %q", first.Secret)
	}
	if !bytes.Equal(first.Hash, HashToken(first.Secret)) {
		t.Errorf("hash = %x, want the hash of the secret", first.Hash)
	}
}

func TestExpirationValidate(t *testing.T) {
	tests := []struct {
		name       string
		expiration Expiration
		valid      bool
	}{
		{"days", Expiration{InDays: 90}, true},
		{"never", Expiration{Never: true}, true},
		{"neither", Expiration{}, false},
		{"both", Expiration{InDays: 30, Never: true}, false},
		{"negative days", Expiration{InDays: -1}, false},
		{"too many days", Expiration{InDays: MaxExpirationDays + 1}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.expiration.Validate(); (err == nil) != test.valid {
				t.Errorf("Validate() = %v, want valid %t", err, test.valid)
			}
		})
	}
}

func TestExpirationExpiresAt(t *testing.T) {
	issuedAt := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	if got := (Expiration{Never: true}).ExpiresAt(issuedAt); got != nil {
		t.Errorf("ExpiresAt() of a never-expiring token = %v, want nil", got)
	}
	if got := (Expiration{InDays: 30}).ExpiresAt(issuedAt); got == nil || !got.Equal(issuedAt.AddDate(0, 0, 30)) {
		t.Errorf("ExpiresAt() = %v, want 30 days after issuing", got)
	}
}
