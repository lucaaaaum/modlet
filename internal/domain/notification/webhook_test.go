package notification

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func TestNewSecretIsAStandardWebhooksSecret(t *testing.T) {
	secret := NewSecret()

	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, SecretPrefix))
	if !strings.HasPrefix(secret, SecretPrefix) || err != nil || len(key) != 32 {
		t.Errorf("secret = %q, want %q followed by 32 bytes in base64", secret, SecretPrefix)
	}
	if NewSecret() == secret {
		t.Errorf("two secrets are both %q", secret)
	}
}

// The expected signature is the one in the Standard Webhooks reference
// libraries' tests, so clients using them can verify modlet's deliveries.
func TestSignMatchesTheStandardWebhooksReference(t *testing.T) {
	got, err := Sign(
		"whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw",
		"msg_p5jXN8AQM9LWM0D4loKWxJek",
		time.Unix(1614265330, 0),
		[]byte(`{"test": 2432232314}`),
	)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	if want := "v1,g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE="; got != want {
		t.Errorf("Sign() = %q, want %q", got, want)
	}
}

func TestSignRejectsAMalformedSecret(t *testing.T) {
	for _, secret := range []string{"MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", "whsec_not base64!"} {
		if _, err := Sign(secret, "msg", time.Now(), nil); err == nil {
			t.Errorf("Sign() with secret %q succeeded, want an error", secret)
		}
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		url   string
		valid bool
	}{
		{"https://forum.example.com/modlet", true},
		{"http://localhost:3000/hook", true},
		{"http://127.0.0.1/hook", true},
		{"http://[::1]:8000/hook", true},
		{"http://forum.example.com/modlet", false},
		{"ftp://forum.example.com/modlet", false},
		{"forum.example.com/modlet", false},
		{"", false},
	}
	for _, test := range tests {
		t.Run(test.url, func(t *testing.T) {
			if err := ValidateURL(test.url); (err == nil) != test.valid {
				t.Errorf("ValidateURL() = %v, want valid %t", err, test.valid)
			}
		})
	}
}
