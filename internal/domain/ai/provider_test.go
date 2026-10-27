package ai_test

import (
	"errors"
	"modlet/internal/domain/ai"
	"testing"
)

func TestParseModelRef(t *testing.T) {
	tests := []struct {
		ref  string
		want ai.ModelRef
	}{
		{"openai/gpt-5", ai.ModelRef{Provider: "openai", Model: "gpt-5"}},
		{"openrouter/anthropic/claude-sonnet-5-5", ai.ModelRef{Provider: "openrouter", Model: "anthropic/claude-sonnet-5-5"}},
		{"local/llama3:8b", ai.ModelRef{Provider: "local", Model: "llama3:8b"}},
	}
	for _, test := range tests {
		t.Run(test.ref, func(t *testing.T) {
			got, err := ai.ParseModelRef(test.ref)
			if err != nil {
				t.Fatalf("ParseModelRef(%q) returned error: %v", test.ref, err)
			}
			if got != test.want {
				t.Errorf("ParseModelRef(%q) = %+v, want %+v", test.ref, got, test.want)
			}
			if got.String() != test.ref {
				t.Errorf("ParseModelRef(%q).String() = %q, want the original reference", test.ref, got.String())
			}
		})
	}
}

func TestParseModelRefRejectsMalformedReferences(t *testing.T) {
	for _, ref := range []string{"", "gpt-5", "/gpt-5", "openai/", "/"} {
		t.Run(ref, func(t *testing.T) {
			if _, err := ai.ParseModelRef(ref); !errors.Is(err, ai.ErrInvalidModelRef) {
				t.Errorf("ParseModelRef(%q) error = %v, want %v", ref, err, ai.ErrInvalidModelRef)
			}
		})
	}
}
