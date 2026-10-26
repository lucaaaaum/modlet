package ai

import (
	"errors"
	"strings"
)

// ProviderKind is the API a provider speaks, which decides how it is called.
type ProviderKind string

const (
	ProviderKindOpenAI       ProviderKind = "openai"
	ProviderKindAnthropic    ProviderKind = "anthropic"
	ProviderKindGoogle       ProviderKind = "google"
	ProviderKindOpenRouter   ProviderKind = "openrouter"
	ProviderKindOpenAICompat ProviderKind = "openai_compat"
	ProviderKindOllama       ProviderKind = "ollama"
)

// Values lists every provider kind.
func (ProviderKind) Values() []string {
	return []string{
		string(ProviderKindOpenAI),
		string(ProviderKindAnthropic),
		string(ProviderKindGoogle),
		string(ProviderKindOpenRouter),
		string(ProviderKindOpenAICompat),
		string(ProviderKindOllama),
	}
}

// Effort is how much a model should reason before answering. Providers that
// lack a level get the closest one they support.
type Effort string

const (
	EffortNone    Effort = "none"
	EffortMinimal Effort = "minimal"
	EffortLow     Effort = "low"
	EffortMedium  Effort = "medium"
	EffortHigh    Effort = "high"
	EffortXHigh   Effort = "xhigh"
	EffortMax     Effort = "max"
)

// Values lists every effort level, from least to most reasoning.
func (Effort) Values() []string {
	return []string{
		string(EffortNone),
		string(EffortMinimal),
		string(EffortLow),
		string(EffortMedium),
		string(EffortHigh),
		string(EffortXHigh),
		string(EffortMax),
	}
}

// ModelRef names a model as "provider/model", where provider is the name of a
// registered provider and model is the identifier that provider knows it by.
type ModelRef struct {
	Provider string
	Model    string
}

var ErrInvalidModelRef = errors.New(`model must have the form "provider/model"`)

// ParseModelRef splits a reference on its first slash, since model
// identifiers may contain slashes themselves (e.g. "openrouter/anthropic/claude-sonnet-5-5").
func ParseModelRef(ref string) (ModelRef, error) {
	provider, model, found := strings.Cut(ref, "/")
	if !found || provider == "" || model == "" {
		return ModelRef{}, ErrInvalidModelRef
	}
	return ModelRef{Provider: provider, Model: model}, nil
}

func (r ModelRef) String() string {
	return r.Provider + "/" + r.Model
}
