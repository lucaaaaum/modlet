package handlers

import (
	"encoding/json"
	"modlet/ent"
	"modlet/ent/report"
	appai "modlet/internal/application/ai"
	"modlet/internal/application/moderation"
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

func TestListReportsFilters(t *testing.T) {
	client, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	NewReportHandler(manager, nil, true).MapEndpoints(api)

	providerEntity := client.Provider.Create().SetName("local").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	profileEntity := client.Profile.Create().SetName("forum").SetProvider(providerEntity).SetModel("llama").SaveX(t.Context())
	newAt := func(status report.Status, profile *ent.Profile, createdAt time.Time) uuid.UUID {
		create := client.Report.Create().SetPayload([]byte(`{}`)).SetStatus(status).SetCreatedAt(createdAt)
		if profile != nil {
			create.SetProfile(profile)
		}
		return create.SaveX(t.Context()).ID
	}
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	oldPending := newAt(report.StatusPending, nil, day)
	reviewed := newAt(report.StatusReviewed, profileEntity, day.Add(24*time.Hour))
	failed := newAt(report.StatusFailed, nil, day.Add(48*time.Hour))
	newPending := newAt(report.StatusPending, profileEntity, day.Add(72*time.Hour))

	tests := []struct {
		name  string
		query string
		want  []uuid.UUID
	}{
		{"everything, newest first", "", []uuid.UUID{newPending, failed, reviewed, oldPending}},
		{"one status", "?status=pending", []uuid.UUID{newPending, oldPending}},
		{"several statuses", "?status=reviewed,failed", []uuid.UUID{failed, reviewed}},
		{"by profile", "?profile=" + profileEntity.ID.String(), []uuid.UUID{newPending, reviewed}},
		{"created after, inclusive", "?created_after=2026-12-02T00:00:00Z", []uuid.UUID{newPending, failed, reviewed}},
		{"created before, exclusive", "?created_before=2026-12-02T00:00:00Z", []uuid.UUID{oldPending}},
		{"combined", "?status=pending&created_after=2026-12-02T00:00:00Z", []uuid.UUID{newPending}},
		{"paged", "?limit=2&offset=1", []uuid.UUID{failed, reviewed}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := api.Get("/reports" + test.query)
			if response.Code != http.StatusOK {
				t.Fatalf("GET /reports%s = %d: %s", test.query, response.Code, response.Body)
			}
			var page PageBody[moderation.ReportDto]
			if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
				t.Fatalf("decoding the page: %v", err)
			}
			got := make([]uuid.UUID, len(page.Items))
			for i, item := range page.Items {
				got[i] = item.Id
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("GET /reports%s = %v, want %v", test.query, got, test.want)
			}
		})
	}

	if response := api.Get("/reports?status=archived"); response.Code != http.StatusUnprocessableEntity {
		t.Errorf("GET /reports?status=archived = %d, want 422", response.Code)
	}
}
