package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	appai "modlet/internal/application/ai"
	"modlet/internal/domain/ai"
	"modlet/internal/infrastructure/encryption"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
)

func TestValidateProviderAccess(t *testing.T) {
	tests := []struct {
		name    string
		kind    ai.ProviderKind
		baseURL string
		hasKey  bool
		valid   bool
	}{
		{"openai with key", ai.ProviderKindOpenAI, "", true, true},
		{"openai without key", ai.ProviderKindOpenAI, "https://example.com", false, false},
		{"anthropic without key", ai.ProviderKindAnthropic, "", false, false},
		{"google without key", ai.ProviderKindGoogle, "", false, false},
		{"openrouter without key", ai.ProviderKindOpenRouter, "", false, false},
		{"openai_compat with base url only", ai.ProviderKindOpenAICompat, "https://example.com", false, true},
		{"openai_compat without base url", ai.ProviderKindOpenAICompat, "", true, false},
		{"ollama without base url or key", ai.ProviderKindOllama, "", false, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateProviderAccess(test.kind, test.baseURL, test.hasKey)
			if test.valid {
				if err != nil {
					t.Errorf("validateProviderAccess returned error: %v", err)
				}
				return
			}
			assertStatus(t, err, http.StatusUnprocessableEntity)
		})
	}
}

func assertStatus(t *testing.T, err error, want int) {
	t.Helper()
	var statusErr huma.StatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("error = %v, want a huma.StatusError with status %d", err, want)
	}
	if got := statusErr.GetStatus(); got != want {
		t.Errorf("status = %d, want %d (%v)", got, want, err)
	}
}

func TestProviderAPIKeysAreStoredSealed(t *testing.T) {
	client, manager, _ := newTestDatabase(t)
	cipher, err := encryption.NewCipher(bytes.Repeat([]byte{1}, encryption.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	_, api := humatest.New(t)
	NewProviderHandler(manager, cipher).MapEndpoints(api)

	response := api.Post("/providers", map[string]any{"name": "openai", "kind": "openai", "api_key": "sk-secret"})
	if response.Code != http.StatusCreated {
		t.Fatalf("POST /providers = %d: %s", response.Code, response.Body)
	}
	var created appai.ProviderDto
	json.Unmarshal(response.Body.Bytes(), &created)
	stored := client.Provider.GetX(t.Context(), created.Id).EncryptedAPIKey
	if !created.HasAPIKey || bytes.Contains(stored, []byte("sk-secret")) {
		t.Fatalf("has_api_key = %v, stored %q, want a sealed key", created.HasAPIKey, stored)
	}
	if opened, err := cipher.Open(stored); err != nil || opened != "sk-secret" {
		t.Errorf("opening the stored key = %q, %v, want sk-secret", opened, err)
	}

	response = api.Patch("/providers/"+created.Id.String(), map[string]any{"api_key": ""})
	if response.Code != http.StatusUnprocessableEntity {
		t.Errorf("clearing an openai key = %d, want 422", response.Code)
	}

	local := client.Provider.Create().SetName("local").SetKind(ai.ProviderKindOllama).
		SetEncryptedAPIKey(cipher.Seal("token")).SaveX(t.Context())
	response = api.Patch("/providers/"+local.ID.String(), map[string]any{"api_key": ""})
	if response.Code != http.StatusOK || client.Provider.GetX(t.Context(), local.ID).EncryptedAPIKey != nil {
		t.Errorf("clearing an ollama key = %d, want 200 and no key left", response.Code)
	}
}

func TestProvidersThroughTheAPI(t *testing.T) {
	_, api := newTestApi(t)

	created := call(t, api, http.MethodPost, "/ai/providers", map[string]any{"name": "openai", "kind": "openai", "api_key": "sk-1"}, http.StatusCreated)
	call(t, api, http.MethodPost, "/ai/providers", map[string]any{"name": "local", "kind": "ollama"}, http.StatusCreated)
	call(t, api, http.MethodPost, "/ai/providers", map[string]any{"name": "nokey", "kind": "anthropic"}, http.StatusUnprocessableEntity)
	call(t, api, http.MethodPost, "/ai/providers", map[string]any{"name": "openai", "kind": "openai", "api_key": "sk-2"}, http.StatusConflict)
	if created["has_api_key"] != true {
		t.Errorf("created provider = %v, want has_api_key", created)
	}

	if page := call(t, api, http.MethodGet, "/ai/providers?limit=1", nil, http.StatusOK); len(items(page)) != 1 || page["total_count"] != float64(2) {
		t.Errorf("GET /ai/providers?limit=1 = %v, want one of two", page)
	}

	id := created["id"].(string)
	updated := call(t, api, http.MethodPatch, "/ai/providers/"+id, map[string]any{
		"description": "main account", "base_url": "https://proxy.test/v1", "api_key": "sk-3", "status": "inactive",
	}, http.StatusOK)
	if updated["description"] != "main account" || updated["status"] != "inactive" || updated["base_url"] != "https://proxy.test/v1" {
		t.Errorf("updated provider = %v", updated)
	}
	call(t, api, http.MethodPatch, "/ai/providers/"+id, map[string]any{"base_url": ""}, http.StatusOK)
	call(t, api, http.MethodPatch, "/ai/providers/"+id, map[string]any{"api_key": ""}, http.StatusUnprocessableEntity)
	call(t, api, http.MethodPatch, "/ai/providers/"+uuid.NewString(), map[string]any{"description": "x"}, http.StatusNotFound)
}
