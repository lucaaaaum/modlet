package handlers

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"modlet/internal/application/moderation"
	"modlet/internal/application/system"
	"modlet/internal/domain/ai"
)

func TestSystemSettingsThroughTheAPI(t *testing.T) {
	_, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	configured := system.Configured{
		Settings: system.Settings{DefaultSystemPrompt: "Be fair.", PromptInjectionGuard: true},
		Locked:   map[system.Key]bool{system.KeyPromptInjectionGuard: true},
	}
	NewSystemHandler(manager, configured).MapEndpoints(api)

	response := api.Patch("/system/settings", map[string]any{"moderation": map[string]any{"default_system_prompt": "Be strict."}})
	if response.Code != http.StatusOK {
		t.Fatalf("PATCH /system/settings = %d: %s", response.Code, response.Body)
	}
	response = api.Get("/system/settings")
	var settings system.SystemSettingsDto
	json.Unmarshal(response.Body.Bytes(), &settings)
	want := system.ModerationSettingsDto{
		DefaultSystemPrompt:  system.TextSettingDto{Value: "Be strict."},
		PromptInjectionGuard: system.BoolSettingDto{Value: true, Locked: true},
	}
	if settings.Moderation != want {
		t.Errorf("GET /system/settings = %+v, want %+v", settings.Moderation, want)
	}

	tests := []struct {
		name   string
		body   map[string]any
		status int
	}{
		{"a locked setting", map[string]any{"prompt_injection_guard": false}, http.StatusConflict},
		{"a blank prompt", map[string]any{"default_system_prompt": " "}, http.StatusUnprocessableEntity},
		{"an empty prompt", map[string]any{"default_system_prompt": ""}, http.StatusUnprocessableEntity},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if response := api.Patch("/system/settings", map[string]any{"moderation": test.body}); response.Code != test.status {
				t.Errorf("PATCH /system/settings = %d, want %d: %s", response.Code, test.status, response.Body)
			}
		})
	}
}

func TestRetentionSettingsThroughTheAPI(t *testing.T) {
	_, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	configured := system.Configured{Locked: map[system.Key]bool{system.KeyRetentionUnreviewedDays: true}}
	NewSystemHandler(manager, configured).MapEndpoints(api)

	response := api.Patch("/system/settings", map[string]any{"retention": map[string]any{"positive_days": 365, "negative_days": 30}})
	if response.Code != http.StatusOK {
		t.Fatalf("PATCH /system/settings = %d: %s", response.Code, response.Body)
	}
	var settings system.SystemSettingsDto
	json.Unmarshal(response.Body.Bytes(), &settings)
	want := system.RetentionSettingsDto{
		PositiveDays:   system.IntSettingDto{Value: 365},
		NegativeDays:   system.IntSettingDto{Value: 30},
		UnreviewedDays: system.IntSettingDto{Locked: true},
	}
	if settings.Retention != want {
		t.Errorf("PATCH /system/settings = %+v, want %+v", settings.Retention, want)
	}

	tests := []struct {
		name   string
		body   map[string]any
		status int
	}{
		{"a locked period", map[string]any{"unreviewed_days": 7}, http.StatusConflict},
		{"over ten years", map[string]any{"inconclusive_days": 3651}, http.StatusUnprocessableEntity},
		{"negative", map[string]any{"positive_days": -1}, http.StatusUnprocessableEntity},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if response := api.Patch("/system/settings", map[string]any{"retention": test.body}); response.Code != test.status {
				t.Errorf("PATCH /system/settings = %d, want %d: %s", response.Code, test.status, response.Body)
			}
		})
	}
}

func TestRegisteringAReportTakesWhatTheSettingsSay(t *testing.T) {
	client, manager, db := newTestDatabase(t)
	_, api := humatest.New(t)
	configured := system.Configured{
		Settings: system.Settings{DefaultSystemPrompt: "Be fair.", PromptInjectionGuard: true},
		Locked:   map[system.Key]bool{},
	}
	NewReportHandler(manager, newTestJobInserter(t, db), configured).MapEndpoints(api)
	NewSystemHandler(manager, configured).MapEndpoints(api)
	client.Provider.Create().SetName("local").SetKind(ai.ProviderKindOllama).SaveX(t.Context())

	register := func(configuration map[string]any) moderation.ReportConfigurationDto {
		t.Helper()
		configuration["model"] = "local/llama"
		response := api.Post("/reports", map[string]any{"payload": map[string]any{}, "configuration": configuration})
		if response.Code != http.StatusCreated {
			t.Fatalf("POST /reports = %d: %s", response.Code, response.Body)
		}
		var report moderation.ReportDto
		json.Unmarshal(response.Body.Bytes(), &report)
		return *report.Configuration
	}

	if got := register(map[string]any{}); got.SystemPrompt != "Be fair." || !got.PromptInjectionGuard {
		t.Errorf("with the configured settings, got %q and guard %v", got.SystemPrompt, got.PromptInjectionGuard)
	}
	api.Patch("/system/settings", map[string]any{"moderation": map[string]any{"default_system_prompt": "Be strict.", "prompt_injection_guard": false}})
	if got := register(map[string]any{}); got.SystemPrompt != "Be strict." || got.PromptInjectionGuard {
		t.Errorf("with the saved settings, got %q and guard %v", got.SystemPrompt, got.PromptInjectionGuard)
	}
	if got := register(map[string]any{"system_prompt": "Be kind.", "prompt_injection_guard": true}); got.SystemPrompt != "Be kind." || !got.PromptInjectionGuard {
		t.Errorf("with the registration's own, got %q and guard %v", got.SystemPrompt, got.PromptInjectionGuard)
	}
}
