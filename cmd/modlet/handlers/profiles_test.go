package handlers

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestProfilesThroughTheAPI(t *testing.T) {
	client, api := newTestApi(t)
	call(t, api, http.MethodPost, "/ai/providers", map[string]any{"name": "local", "kind": "ollama"}, http.StatusCreated)
	call(t, api, http.MethodPost, "/ai/mcp", map[string]any{"name": "forum", "description": "", "url": "https://forum.test/mcp"}, http.StatusCreated)
	hook := call(t, api, http.MethodPost, "/webhooks", map[string]any{"name": "hook", "url": "https://hook.test"}, http.StatusCreated)
	global := call(t, api, http.MethodPost, "/webhooks", map[string]any{"name": "everything", "url": "https://all.test", "global": true}, http.StatusCreated)

	body := func(name string, changes map[string]any) map[string]any {
		profile := map[string]any{"name": name, "model": "local/llama", "effort": "high", "mcp_servers": []string{"forum"}, "webhooks": []any{hook["id"]}}
		for key, value := range changes {
			profile[key] = value
		}
		return profile
	}
	created := call(t, api, http.MethodPost, "/ai/profiles", body("forum", map[string]any{"extra_review_schema": map[string]any{
		"type": "object", "properties": map[string]any{"summary": map[string]any{"type": "string"}, "tags": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}},
	}}), http.StatusCreated)
	call(t, api, http.MethodPost, "/ai/profiles", body("forum", nil), http.StatusConflict)
	call(t, api, http.MethodPost, "/ai/profiles", body("unknown", map[string]any{"model": "nobody/llama"}), http.StatusUnprocessableEntity)
	call(t, api, http.MethodPost, "/ai/profiles", body("no-slash", map[string]any{"model": "llama"}), http.StatusUnprocessableEntity)
	call(t, api, http.MethodPost, "/ai/profiles", body("missing-server", map[string]any{"mcp_servers": []string{"shop"}}), http.StatusUnprocessableEntity)
	call(t, api, http.MethodPost, "/ai/profiles", body("global-hook", map[string]any{"webhooks": []any{global["id"]}}), http.StatusUnprocessableEntity)

	id := created["id"].(string)
	got := call(t, api, http.MethodGet, "/ai/profiles/"+id, nil, http.StatusOK)
	if got["name"] != "forum" || got["model"] != "local/llama" {
		t.Errorf("GET /ai/profiles/%s = %v", id, got)
	}
	call(t, api, http.MethodGet, "/ai/profiles/"+uuid.NewString(), nil, http.StatusNotFound)
	if page := call(t, api, http.MethodGet, "/ai/profiles", nil, http.StatusOK); len(items(page)) != 1 {
		t.Errorf("GET /ai/profiles = %v, want one profile", page)
	}

	registered := call(t, api, http.MethodPost, "/reports", map[string]any{"profile": id, "payload": map[string]any{"text": "hi"}}, http.StatusCreated)
	configuration, _ := registered["configuration"].(map[string]any)
	if servers, _ := configuration["mcp_servers"].([]any); len(servers) != 1 || configuration["extra_review_schema"] == nil {
		t.Errorf("configuration from the profile = %v, want its server and schema", configuration)
	}

	updated := call(t, api, http.MethodPatch, "/ai/profiles/"+id, map[string]any{"description": "for the forum", "status": "inactive"}, http.StatusOK)
	if updated["description"] != "for the forum" || updated["status"] != "inactive" {
		t.Errorf("PATCH /ai/profiles/%s = %v", id, updated)
	}
	call(t, api, http.MethodPatch, "/ai/profiles/"+uuid.NewString(), map[string]any{"description": "x"}, http.StatusNotFound)
	call(t, api, http.MethodPost, "/reports", map[string]any{"profile": id, "payload": map[string]any{"text": "hi"}}, http.StatusUnprocessableEntity)
	if n := client.Report.Query().CountX(t.Context()); n != 1 {
		t.Errorf("%d reports, want only the one registered while the profile was active", n)
	}
}
