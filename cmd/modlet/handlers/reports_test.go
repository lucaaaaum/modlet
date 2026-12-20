package handlers

import (
	"encoding/json"
	"modlet/ent/report"
	appai "modlet/internal/application/ai"
	"modlet/internal/domain/ai"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
)

func TestResolveSetupRequiresProfileOrModel(t *testing.T) {
	effort := ai.EffortHigh
	tests := []struct {
		name string
		body RegisterReportBody
	}{
		{"empty body", RegisterReportBody{}},
		{"configuration without model", RegisterReportBody{Configuration: &ReportConfigurationBody{
			Effort:     &effort,
			MCPServers: []uuid.UUID{uuid.New()},
		}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// A nil client proves the setup is rejected before any query.
			_, err := resolveSetup(t.Context(), nil, test.body)
			assertStatus(t, err, http.StatusUnprocessableEntity)
		})
	}
}

func TestResolveSetupRejectsMalformedModel(t *testing.T) {
	body := RegisterReportBody{Configuration: &ReportConfigurationBody{Model: "gpt-5"}}
	_, err := resolveSetup(t.Context(), nil, body)
	assertStatus(t, err, http.StatusUnprocessableEntity)
}

func TestOverrideSetupReplacesOnlyTheGivenFields(t *testing.T) {
	profileEffort, requestEffort := ai.EffortLow, ai.EffortHigh
	profileSteps := 10
	profileServers := []uuid.UUID{uuid.New()}
	tests := []struct {
		name          string
		configuration ReportConfigurationBody
		want          reportSetup
	}{
		{"nothing given", ReportConfigurationBody{}, reportSetup{
			model: "gpt-5", effort: &profileEffort, systemPrompt: "profile", maxSteps: &profileSteps, mcpServers: profileServers,
		}},
		{"effort and prompt given", ReportConfigurationBody{Effort: &requestEffort, SystemPrompt: new("")}, reportSetup{
			model: "gpt-5", effort: &requestEffort, systemPrompt: "", maxSteps: &profileSteps, mcpServers: profileServers,
		}},
		{"empty server list given", ReportConfigurationBody{MCPServers: []uuid.UUID{}}, reportSetup{
			model: "gpt-5", effort: &profileEffort, systemPrompt: "profile", maxSteps: &profileSteps, mcpServers: []uuid.UUID{},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setup := reportSetup{
				model: "gpt-5", effort: &profileEffort, systemPrompt: "profile", maxSteps: &profileSteps, mcpServers: profileServers,
			}
			// Without a model there is no provider to look up, so no client is needed.
			if err := overrideSetup(t.Context(), nil, &setup, test.configuration); err != nil {
				t.Fatalf("overrideSetup() error = %v", err)
			}
			if setup.model != test.want.model || *setup.effort != *test.want.effort ||
				setup.systemPrompt != test.want.systemPrompt || *setup.maxSteps != *test.want.maxSteps ||
				len(setup.mcpServers) != len(test.want.mcpServers) {
				t.Errorf("setup = %+v, want %+v", setup, test.want)
			}
		})
	}
}

func TestOverrideSetupReplacesTheExtraReviewSchema(t *testing.T) {
	profileSchema := &ai.OutputSchema{Type: ai.SchemaTypeObject, Properties: map[string]*ai.OutputSchema{"severity": {Type: ai.SchemaTypeString}}}
	requestSchema := &appai.OutputSchemaDto{Type: ai.SchemaTypeObject, Properties: map[string]*appai.OutputSchemaDto{"category": {Type: ai.SchemaTypeString}}}

	kept := reportSetup{extraReviewSchema: profileSchema}
	if err := overrideSetup(t.Context(), nil, &kept, ReportConfigurationBody{}); err != nil {
		t.Fatalf("overrideSetup() error = %v", err)
	}
	if kept.extraReviewSchema != profileSchema {
		t.Errorf("schema = %+v, want the profile's", kept.extraReviewSchema)
	}

	replaced := reportSetup{extraReviewSchema: profileSchema}
	if err := overrideSetup(t.Context(), nil, &replaced, ReportConfigurationBody{ExtraReviewSchema: requestSchema}); err != nil {
		t.Fatalf("overrideSetup() error = %v", err)
	}
	if _, ok := replaced.extraReviewSchema.Properties["category"]; !ok || len(replaced.extraReviewSchema.Properties) != 1 {
		t.Errorf("schema = %+v, want the request's", replaced.extraReviewSchema)
	}
}

func TestOverrideSetupReplacesThePromptInjectionGuard(t *testing.T) {
	tests := []struct {
		name    string
		profile *bool
		request *bool
		want    *bool
	}{
		{"neither chooses", nil, nil, nil},
		{"only the profile chooses", new(false), nil, new(false)},
		{"the request overrides the profile", new(false), new(true), new(true)},
		{"only the request chooses", nil, new(false), new(false)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setup := reportSetup{model: "gpt-5", promptInjectionGuard: test.profile}
			if err := overrideSetup(t.Context(), nil, &setup, ReportConfigurationBody{PromptInjectionGuard: test.request}); err != nil {
				t.Fatalf("overrideSetup() error = %v", err)
			}
			if got := setup.promptInjectionGuard; (got == nil) != (test.want == nil) || got != nil && *got != *test.want {
				t.Errorf("guard = %v, want %v", got, test.want)
			}
		})
	}
}

func TestOverrideSetupReplacesTheWebhooks(t *testing.T) {
	profileWebhooks, requestWebhooks := []uuid.UUID{uuid.New()}, []uuid.UUID{uuid.New(), uuid.New()}
	tests := []struct {
		name    string
		request []uuid.UUID
		want    []uuid.UUID
	}{
		{"none given keeps the profile's", nil, profileWebhooks},
		{"a list replaces the profile's", requestWebhooks, requestWebhooks},
		{"an empty list leaves none", []uuid.UUID{}, []uuid.UUID{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setup := reportSetup{model: "gpt-5", webhooks: profileWebhooks}
			if err := overrideSetup(t.Context(), nil, &setup, ReportConfigurationBody{Webhooks: test.request}); err != nil {
				t.Fatalf("overrideSetup() error = %v", err)
			}
			if !slices.Equal(setup.webhooks, test.want) {
				t.Errorf("webhooks = %v, want %v", setup.webhooks, test.want)
			}
		})
	}
}

func TestDeleteReportTakesItsHistoryAlong(t *testing.T) {
	client, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	NewReportHandler(manager, nil, true).MapEndpoints(api)
	providerEntity := client.Provider.Create().SetName("local").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	reportId := client.Report.Create().SetPayload([]byte(`{}`)).SaveX(t.Context()).ID
	client.ReportConfiguration.Create().SetReportID(reportId).SetProvider(providerEntity).SetModel("llama").
		SetPromptInjectionGuard(true).SaveX(t.Context())
	client.ReportAttempt.Create().SetReportID(reportId).SetStatus("failed").SetError("rate limited").
		SetStartedAt(time.Now()).SetFinishedAt(time.Now()).SaveX(t.Context())

	if response := api.Delete("/reports/" + reportId.String()); response.Code != http.StatusNoContent {
		t.Fatalf("DELETE /reports/{id} = %d: %s", response.Code, response.Body)
	}
	if count := client.Report.Query().CountX(t.Context()) +
		client.ReportAttempt.Query().CountX(t.Context()) + client.ReportConfiguration.Query().CountX(t.Context()); count != 0 {
		t.Errorf("%d rows left of the report, want none", count)
	}
	if response := api.Delete("/reports/" + reportId.String()); response.Code != http.StatusNotFound {
		t.Errorf("deleting it again = %d, want 404", response.Code)
	}
}

func TestDeleteReportsFilters(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		query func(ids []uuid.UUID) string
		kept  []int
	}{
		{"some Ids", func(ids []uuid.UUID) string { return "?ids=" + ids[0].String() + "," + ids[2].String() }, []int{1, 3}},
		{"a range of Ids", func(ids []uuid.UUID) string { return "?from_id=" + ids[1].String() + "&to_id=" + ids[2].String() }, []int{0, 3}},
		{"older than a date", func([]uuid.UUID) string { return "?created_before=2026-12-03T00:00:00Z" }, []int{2, 3}},
		{"a period", func([]uuid.UUID) string {
			return "?created_after=2026-12-02T00:00:00Z&created_before=2026-12-04T00:00:00Z"
		}, []int{0, 3}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, manager, _ := newTestDatabase(t)
			_, api := humatest.New(t)
			NewReportHandler(manager, nil, true).MapEndpoints(api)
			ids := make([]uuid.UUID, 4)
			for i := range ids {
				ids[i] = client.Report.Create().SetPayload([]byte(`{}`)).SetCreatedAt(day.Add(time.Duration(i) * 24 * time.Hour)).SaveX(t.Context()).ID
			}

			response := api.Delete("/reports" + test.query(ids))
			if response.Code != http.StatusOK {
				t.Fatalf("DELETE /reports = %d: %s", response.Code, response.Body)
			}
			var body struct{ Deleted int }
			json.Unmarshal(response.Body.Bytes(), &body)
			kept := client.Report.Query().Order(report.ByID()).IDsX(t.Context())
			want := make([]uuid.UUID, len(test.kept))
			for i, index := range test.kept {
				want[i] = ids[index]
			}
			if !slices.Equal(kept, want) || body.Deleted != len(ids)-len(want) {
				t.Errorf("deleted %d, kept %v, want %d deleted and %v kept", body.Deleted, kept, len(ids)-len(want), want)
			}
		})
	}
}

func TestDeleteReportsNeedsAFilter(t *testing.T) {
	client, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	NewReportHandler(manager, nil, true).MapEndpoints(api)
	client.Report.Create().SetPayload([]byte(`{}`)).SaveX(t.Context())

	if response := api.Delete("/reports"); response.Code != http.StatusUnprocessableEntity {
		t.Errorf("DELETE /reports without filters = %d, want 422", response.Code)
	}
	if count := client.Report.Query().CountX(t.Context()); count != 1 {
		t.Errorf("%d reports left, want the one kept", count)
	}
}
