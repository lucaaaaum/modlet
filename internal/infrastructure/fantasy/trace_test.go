package fantasy

import (
	"modlet/internal/domain/moderation"
	"testing"

	"charm.land/fantasy"
)

func TestTraceRecorderAddsTheUsageOfEveryStepAndCall(t *testing.T) {
	recorder := &traceRecorder{}
	steps := []fantasy.StepResult{
		{Response: fantasy.Response{Usage: fantasy.Usage{InputTokens: 100, OutputTokens: 10, ReasoningTokens: 5, CacheReadTokens: 50}}},
	}
	if recorder.recordStepUsage(steps) {
		t.Errorf("recordStepUsage() = true, want it never to stop the agent")
	}
	steps = append(steps, fantasy.StepResult{Response: fantasy.Response{Usage: fantasy.Usage{InputTokens: 200, OutputTokens: 20, CacheCreationTokens: 7}}})
	recorder.recordStepUsage(steps)
	recorder.recordUsage(fantasy.Usage{InputTokens: 300, OutputTokens: 30})

	want := moderation.Usage{InputTokens: 600, OutputTokens: 60, ReasoningTokens: 5, CacheCreationTokens: 7, CacheReadTokens: 50}
	if got := recorder.snapshot().Usage; got != want {
		t.Errorf("usage = %+v, want %+v", got, want)
	}
}
