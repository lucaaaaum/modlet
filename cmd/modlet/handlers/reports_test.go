package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"modlet/cmd/modlet/workers"
	"modlet/ent"
	"modlet/ent/report"
	appai "modlet/internal/application/ai"
	"modlet/internal/application/moderation"
	"modlet/internal/application/system"
	"modlet/internal/domain/ai"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

var guarded = system.Configured{
	Settings: system.Settings{PromptInjectionGuard: true},
	Locked:   map[system.Key]bool{},
}

func TestResolveSetupRequiresProfileOrModel(t *testing.T) {
	effort := ai.EffortHigh
	tests := []struct {
		name string
		body RegisterReportBody
	}{
		{"empty body", RegisterReportBody{}},
		{"configuration without model", RegisterReportBody{Configuration: &ReportConfigurationBody{
			Effort:     &effort,
			MCPServers: []string{"forum"},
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
		{"empty server list given", ReportConfigurationBody{MCPServers: []string{}}, reportSetup{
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

func TestListReportsFilters(t *testing.T) {
	client, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	NewReportHandler(manager, nil, guarded).MapEndpoints(api)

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
func TestCancelReportCancelsAPendingReportAndItsJob(t *testing.T) {
	client, manager, db := newTestDatabase(t)
	inserter := newTestJobInserter(t, db)
	handler := NewReportHandler(manager, inserter, guarded)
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
	handler := NewReportHandler(manager, newTestJobInserter(t, db), guarded)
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

func TestDeleteReportTakesItsHistoryAlong(t *testing.T) {
	client, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	NewReportHandler(manager, nil, guarded).MapEndpoints(api)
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
			NewReportHandler(manager, nil, guarded).MapEndpoints(api)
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
	NewReportHandler(manager, nil, guarded).MapEndpoints(api)
	client.Report.Create().SetPayload([]byte(`{}`)).SaveX(t.Context())

	if response := api.Delete("/reports"); response.Code != http.StatusUnprocessableEntity {
		t.Errorf("DELETE /reports without filters = %d, want 422", response.Code)
	}
	if count := client.Report.Query().CountX(t.Context()); count != 1 {
		t.Errorf("%d reports left, want the one kept", count)
	}
}
