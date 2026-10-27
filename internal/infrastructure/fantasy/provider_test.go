package fantasy

import (
	"modlet/internal/domain/ai"
	"testing"

	"charm.land/fantasy"
	"charm.land/fantasy/providers/anthropic"
	"charm.land/fantasy/providers/google"
	"charm.land/fantasy/providers/openai"
	"charm.land/fantasy/providers/openaicompat"
	"charm.land/fantasy/providers/openrouter"
)

func TestEffortOptions(t *testing.T) {
	sameLevels := map[ai.Effort]string{
		ai.EffortNone:    "none",
		ai.EffortMinimal: "minimal",
		ai.EffortLow:     "low",
		ai.EffortMedium:  "medium",
		ai.EffortHigh:    "high",
		ai.EffortXHigh:   "xhigh",
		ai.EffortMax:     "max",
	}
	tests := []struct {
		kind ai.ProviderKind
		want map[ai.Effort]string
		read func(fantasy.ProviderOptions) (string, bool)
	}{
		{ai.ProviderKindOpenAI, sameLevels, readOpenAIEffort},
		{
			ai.ProviderKindAnthropic,
			map[ai.Effort]string{
				ai.EffortNone:    "low",
				ai.EffortMinimal: "low",
				ai.EffortLow:     "low",
				ai.EffortMedium:  "medium",
				ai.EffortHigh:    "high",
				ai.EffortXHigh:   "xhigh",
				ai.EffortMax:     "max",
			},
			readAnthropicEffort,
		},
		{
			ai.ProviderKindGoogle,
			map[ai.Effort]string{
				ai.EffortNone:    "MINIMAL",
				ai.EffortMinimal: "MINIMAL",
				ai.EffortLow:     "LOW",
				ai.EffortMedium:  "MEDIUM",
				ai.EffortHigh:    "HIGH",
				ai.EffortXHigh:   "HIGH",
				ai.EffortMax:     "HIGH",
			},
			readGoogleThinkingLevel,
		},
		{
			ai.ProviderKindOpenRouter,
			map[ai.Effort]string{
				ai.EffortNone:    "none",
				ai.EffortMinimal: "minimal",
				ai.EffortLow:     "low",
				ai.EffortMedium:  "medium",
				ai.EffortHigh:    "high",
				ai.EffortXHigh:   "xhigh",
				ai.EffortMax:     "xhigh",
			},
			readOpenRouterEffort,
		},
		{ai.ProviderKindOpenAICompat, sameLevels, readOpenAICompatEffort},
		{ai.ProviderKindOllama, sameLevels, readOpenAICompatEffort},
	}
	for _, test := range tests {
		for _, value := range ai.Effort("").Values() {
			effort := ai.Effort(value)
			t.Run(string(test.kind)+"/"+value, func(t *testing.T) {
				want, ok := test.want[effort]
				if !ok {
					t.Fatalf("no expected %s level for effort %q", test.kind, effort)
				}
				got, ok := test.read(effortOptions(test.kind, &effort))
				if !ok {
					t.Fatalf("effortOptions(%q, %q) has no %s reasoning option", test.kind, effort, test.kind)
				}
				if got != want {
					t.Errorf("effortOptions(%q, %q) = %q, want %q", test.kind, effort, got, want)
				}
			})
		}
	}
}

func readOpenAIEffort(options fantasy.ProviderOptions) (string, bool) {
	data, ok := options[openai.Name].(*openai.ProviderOptions)
	if !ok || data.ReasoningEffort == nil {
		return "", false
	}
	return string(*data.ReasoningEffort), true
}

func readAnthropicEffort(options fantasy.ProviderOptions) (string, bool) {
	data, ok := options[anthropic.Name].(*anthropic.ProviderOptions)
	if !ok || data.Effort == nil {
		return "", false
	}
	return string(*data.Effort), true
}

func readGoogleThinkingLevel(options fantasy.ProviderOptions) (string, bool) {
	data, ok := options[google.Name].(*google.ProviderOptions)
	if !ok || data.ThinkingConfig == nil || data.ThinkingConfig.ThinkingLevel == nil {
		return "", false
	}
	return string(*data.ThinkingConfig.ThinkingLevel), true
}

func readOpenRouterEffort(options fantasy.ProviderOptions) (string, bool) {
	data, ok := options[openrouter.Name].(*openrouter.ProviderOptions)
	if !ok || data.Reasoning == nil || data.Reasoning.Effort == nil {
		return "", false
	}
	return string(*data.Reasoning.Effort), true
}

func readOpenAICompatEffort(options fantasy.ProviderOptions) (string, bool) {
	data, ok := options[openaicompat.Name].(*openaicompat.ProviderOptions)
	if !ok || data.ReasoningEffort == nil {
		return "", false
	}
	return string(*data.ReasoningEffort), true
}

func TestEffortOptionsWithoutEffort(t *testing.T) {
	for _, kind := range ai.ProviderKind("").Values() {
		t.Run(kind, func(t *testing.T) {
			if options := effortOptions(ai.ProviderKind(kind), nil); options != nil {
				t.Errorf("effortOptions(%q, nil) = %v, want nil", kind, options)
			}
		})
	}
}
