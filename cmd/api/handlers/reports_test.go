package handlers

import (
	"modlet/internal/domain/ai"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestApplySetupRejectsAmbiguousSetups(t *testing.T) {
	effort := ai.EffortHigh
	tests := []struct {
		name string
		body RegisterReportBody
	}{
		{"neither profile nor model", RegisterReportBody{}},
		{"effort without model", RegisterReportBody{Effort: &effort}},
		{"profile with model", RegisterReportBody{Profile: "default", Model: "openai/gpt-5"}},
		{"profile with effort", RegisterReportBody{Profile: "default", Effort: &effort}},
		{"profile with mcp servers", RegisterReportBody{Profile: "default", MCPServers: []uuid.UUID{uuid.New()}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// A nil client proves the setup is rejected before any query.
			err := applySetup(t.Context(), nil, nil, test.body)
			assertStatus(t, err, http.StatusUnprocessableEntity)
		})
	}
}

func TestApplySetupRejectsMalformedModel(t *testing.T) {
	err := applySetup(t.Context(), nil, nil, RegisterReportBody{Model: "gpt-5"})
	assertStatus(t, err, http.StatusUnprocessableEntity)
}
