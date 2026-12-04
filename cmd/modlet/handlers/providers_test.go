package handlers

import (
	"errors"
	"modlet/internal/domain/ai"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

func TestValidateProviderAccess(t *testing.T) {
	tests := []struct {
		name    string
		kind    ai.ProviderKind
		baseURL string
		apiKey  string
		valid   bool
	}{
		{"openai with key", ai.ProviderKindOpenAI, "", "sk", true},
		{"openai without key", ai.ProviderKindOpenAI, "https://example.com", "", false},
		{"anthropic without key", ai.ProviderKindAnthropic, "", "", false},
		{"google without key", ai.ProviderKindGoogle, "", "", false},
		{"openrouter without key", ai.ProviderKindOpenRouter, "", "", false},
		{"openai_compat with base url only", ai.ProviderKindOpenAICompat, "https://example.com", "", true},
		{"openai_compat without base url", ai.ProviderKindOpenAICompat, "", "sk", false},
		{"ollama without base url or key", ai.ProviderKindOllama, "", "", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateProviderAccess(test.kind, test.baseURL, test.apiKey)
			if test.valid {
				if err != nil {
					t.Errorf("validateProviderAccess returned error: %v", err)
				}
				return
			}
			assertStatus(t, err, http.StatusUnprocessableEntity)
		})
	}
}

func assertStatus(t *testing.T, err error, want int) {
	t.Helper()
	var statusErr huma.StatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("error = %v, want a huma.StatusError with status %d", err, want)
	}
	if got := statusErr.GetStatus(); got != want {
		t.Errorf("status = %d, want %d (%v)", got, want, err)
	}
}
