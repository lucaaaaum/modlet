package handlers

import (
	"context"
	"database/sql"
	"modlet/cmd/modlet/workers"
	"modlet/ent"
	"modlet/ent/report"
	appai "modlet/internal/application/ai"
	"modlet/internal/domain/ai"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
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
	client := newTestClient(t)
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
			if err := overrideSetup(t.Context(), client, &setup, ReportConfigurationBody{Webhooks: test.request}); err != nil {
				t.Fatalf("overrideSetup() error = %v", err)
			}
			if !slices.Equal(setup.webhooks, test.want) {
				t.Errorf("webhooks = %v, want %v", setup.webhooks, test.want)
			}
		})
	}
}

func TestCancelReportCancelsAPendingReportAndItsJob(t *testing.T) {
	client, manager, db := newTestDatabase(t)
	inserter := newTestJobInserter(t, db)
	handler := NewReportHandler(manager, inserter, true)
	reportId := newPendingReport(t, client)
	job, err := inserter.Insert(t.Context(), workers.ModerationArgs{ReportId: reportId}, nil)
	if err != nil {
		t.Fatalf("inserting the moderation job: %v", err)
	}
	otherId := newPendingReport(t, client)
	otherJob, err := inserter.Insert(t.Context(), workers.ModerationArgs{ReportId: otherId}, nil)
	if err != nil {
		t.Fatalf("inserting the other moderation job: %v", err)
	}

	var response *ReportResponse
	err = manager.Write(t.Context(), func(ctx context.Context) error {
		response, err = handler.CancelReport(ctx, &CancelReportRequest{Id: reportId})
		return err
	})
	if err != nil {
		t.Fatalf("CancelReport() error = %v", err)
	}

	if response.Body.Status != report.StatusCanceled || client.Report.GetX(t.Context(), reportId).Status != report.StatusCanceled {
		t.Errorf("report status = %s, want canceled", response.Body.Status)
	}
	if state := jobState(t, inserter, job.Job.ID); state != rivertype.JobStateCancelled {
		t.Errorf("moderation job state = %s, want cancelled", state)
	}
	if state := jobState(t, inserter, otherJob.Job.ID); state != rivertype.JobStateAvailable {
		t.Errorf("other report's job state = %s, want it untouched", state)
	}
}

func TestCancelReportRefusesReportsNotPending(t *testing.T) {
	client, manager, db := newTestDatabase(t)
	handler := NewReportHandler(manager, newTestJobInserter(t, db), true)
	reviewed := newPendingReport(t, client)
	client.Report.UpdateOneID(reviewed).SetStatus(report.StatusReviewed).ExecX(t.Context())

	tests := []struct {
		name   string
		id     uuid.UUID
		status int
	}{
		{"reviewed", reviewed, http.StatusConflict},
		{"missing", uuid.New(), http.StatusNotFound},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := manager.Write(t.Context(), func(ctx context.Context) error {
				_, err := handler.CancelReport(ctx, &CancelReportRequest{Id: test.id})
				return err
			})
			assertStatus(t, err, test.status)
		})
	}
	if status := client.Report.GetX(t.Context(), reviewed).Status; status != report.StatusReviewed {
		t.Errorf("reviewed report status = %s, want it kept", status)
	}
}

func newPendingReport(t *testing.T, client *ent.Client) uuid.UUID {
	t.Helper()
	providerEntity, err := client.Provider.Query().First(t.Context())
	if ent.IsNotFound(err) {
		providerEntity = client.Provider.Create().SetName("local").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	}
	reportEntity := client.Report.Create().SetPayload([]byte(`{"message":"hi"}`)).SaveX(t.Context())
	client.ReportConfiguration.Create().SetReport(reportEntity).SetProvider(providerEntity).SetModel("llama").
		SetPromptInjectionGuard(true).SaveX(t.Context())
	return reportEntity.ID
}

func jobState(t *testing.T, client *river.Client[*sql.Tx], id int64) rivertype.JobState {
	t.Helper()
	job, err := client.JobGet(t.Context(), id)
	if err != nil {
		t.Fatalf("getting job %d: %v", id, err)
	}
	return job.State
}
