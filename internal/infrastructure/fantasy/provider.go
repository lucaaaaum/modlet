package fantasy

import (
	"cmp"
	"fmt"
	"modlet/internal/domain/ai"
	"net/http"
	"strings"
	"time"

	"charm.land/fantasy"
	"charm.land/fantasy/providers/anthropic"
	"charm.land/fantasy/providers/google"
	"charm.land/fantasy/providers/openai"
	"charm.land/fantasy/providers/openaicompat"
	"charm.land/fantasy/providers/openrouter"
)

// ProviderConfig is what it takes to reach a provider. An empty BaseURL means
// the provider's public endpoint (or, for ollama, a local server).
type ProviderConfig struct {
	Kind    ai.ProviderKind
	BaseURL string
	APIKey  string
}

const defaultOllamaURL = "http://localhost:11434"

func newProvider(config ProviderConfig) (fantasy.Provider, error) {
	httpClient := &http.Client{Timeout: 5 * time.Minute}

	switch config.Kind {
	case ai.ProviderKindOpenAI:
		options := []openai.Option{openai.WithAPIKey(config.APIKey), openai.WithHTTPClient(httpClient)}
		if config.BaseURL != "" {
			options = append(options, openai.WithBaseURL(config.BaseURL))
		}
		return openai.New(options...)
	case ai.ProviderKindAnthropic:
		options := []anthropic.Option{anthropic.WithAPIKey(config.APIKey), anthropic.WithHTTPClient(httpClient)}
		if config.BaseURL != "" {
			options = append(options, anthropic.WithBaseURL(config.BaseURL))
		}
		return anthropic.New(options...)
	case ai.ProviderKindGoogle:
		options := []google.Option{google.WithGeminiAPIKey(config.APIKey), google.WithHTTPClient(httpClient)}
		if config.BaseURL != "" {
			options = append(options, google.WithBaseURL(config.BaseURL))
		}
		return google.New(options...)
	case ai.ProviderKindOpenRouter:
		return openrouter.New(openrouter.WithAPIKey(config.APIKey), openrouter.WithHTTPClient(httpClient))
	case ai.ProviderKindOpenAICompat:
		return openaicompat.New(
			openaicompat.WithBaseURL(config.BaseURL),
			openaicompat.WithAPIKey(config.APIKey),
			openaicompat.WithHTTPClient(httpClient),
		)
	case ai.ProviderKindOllama:
		return openaicompat.New(
			openaicompat.WithBaseURL(strings.TrimSuffix(cmp.Or(config.BaseURL, defaultOllamaURL), "/")+"/v1"),
			openaicompat.WithAPIKey(config.APIKey),
			openaicompat.WithHTTPClient(httpClient),
		)
	default:
		return nil, fmt.Errorf("unsupported provider kind: %s", config.Kind)
	}
}

func effortOptions(kind ai.ProviderKind, effort *ai.Effort) fantasy.ProviderOptions {
	if effort == nil {
		return nil
	}

	switch kind {
	case ai.ProviderKindOpenAI:
		return openai.NewProviderOptions(&openai.ProviderOptions{
			ReasoningEffort: new(openai.ReasoningEffort(*effort)),
		})
	case ai.ProviderKindAnthropic:
		return anthropic.NewProviderOptions(&anthropic.ProviderOptions{
			Effort: new(anthropicEffort(*effort)),
		})
	case ai.ProviderKindGoogle:
		return fantasy.ProviderOptions{
			google.Name: &google.ProviderOptions{
				ThinkingConfig: &google.ThinkingConfig{ThinkingLevel: new(googleThinkingLevel(*effort))},
			},
		}
	case ai.ProviderKindOpenRouter:
		return openrouter.NewProviderOptions(&openrouter.ProviderOptions{
			Reasoning: &openrouter.ReasoningOptions{Effort: new(openRouterEffort(*effort))},
		})
	case ai.ProviderKindOpenAICompat, ai.ProviderKindOllama:
		return openaicompat.NewProviderOptions(&openaicompat.ProviderOptions{
			ReasoningEffort: new(openai.ReasoningEffort(*effort)),
		})
	default:
		return nil
	}
}

func anthropicEffort(effort ai.Effort) anthropic.Effort {
	switch effort {
	case ai.EffortNone, ai.EffortMinimal, ai.EffortLow:
		return anthropic.EffortLow
	case ai.EffortMedium:
		return anthropic.EffortMedium
	case ai.EffortHigh:
		return anthropic.EffortHigh
	case ai.EffortXHigh:
		return anthropic.EffortXHigh
	default:
		return anthropic.EffortMax
	}
}

func googleThinkingLevel(effort ai.Effort) google.ThinkingLevel {
	switch effort {
	case ai.EffortNone, ai.EffortMinimal:
		return google.ThinkingLevelMinimal
	case ai.EffortLow:
		return google.ThinkingLevelLow
	case ai.EffortMedium:
		return google.ThinkingLevelMedium
	default:
		return google.ThinkingLevelHigh
	}
}

func openRouterEffort(effort ai.Effort) openrouter.ReasoningEffort {
	if effort == ai.EffortMax {
		return openrouter.ReasoningEffortXHigh
	}
	return openrouter.ReasoningEffort(effort)
}
