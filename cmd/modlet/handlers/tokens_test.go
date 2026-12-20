package handlers

import (
	"encoding/json"
	domainaccess "modlet/internal/domain/access"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestTokensThroughTheAPI(t *testing.T) {
	_, api, headers := groupsApi(t, domainaccess.GroupAdministrator, domainaccess.GroupMaintenance)
	admin, maintenance := headers[domainaccess.GroupAdministrator], headers[domainaccess.GroupMaintenance]
	do := func(method, path, header string, body any, status int) map[string]any {
		t.Helper()
		args := []any{header}
		if body != nil {
			args = append(args, body)
		}
		response := api.Do(method, path, args...)
		if response.Code != status {
			t.Fatalf("%s %s = %d, want %d: %s", method, path, response.Code, status, response.Body)
		}
		decoded := map[string]any{}
		json.Unmarshal(response.Body.Bytes(), &decoded)
		return decoded
	}

	issued := do(http.MethodPost, "/tokens", admin, map[string]any{"name": "bot", "group": "moderation", "expires_in_days": 30}, http.StatusCreated)
	do(http.MethodPost, "/tokens", admin, map[string]any{"name": "bot", "group": "moderation", "never_expires": true}, http.StatusConflict)
	do(http.MethodPost, "/tokens", admin, map[string]any{"name": "both", "group": "moderation", "never_expires": true, "expires_in_days": 3}, http.StatusUnprocessableEntity)
	do(http.MethodPost, "/tokens", admin, map[string]any{"name": "lost", "group": "nobody", "never_expires": true}, http.StatusUnprocessableEntity)
	id := issued["id"].(string)

	if got := do(http.MethodGet, "/tokens/"+id, admin, nil, http.StatusOK); got["name"] != "bot" || got["token"] != nil {
		t.Errorf("GET /tokens/%s = %v, want it without its secret", id, got)
	}
	do(http.MethodGet, "/tokens/"+uuid.NewString(), admin, nil, http.StatusNotFound)
	if page := do(http.MethodGet, "/tokens?limit=1", admin, nil, http.StatusOK); len(items(page)) != 1 || page["total_count"] != float64(3) {
		t.Errorf("GET /tokens?limit=1 = %v, want one of three", page)
	}

	administrators := items(do(http.MethodGet, "/tokens", admin, nil, http.StatusOK))
	var adminId string
	for _, item := range administrators {
		if token := item.(map[string]any); token["name"] == "caller-administrator" {
			adminId = token["id"].(string)
		}
	}
	do(http.MethodPost, "/tokens/"+adminId+"/revoke", maintenance, nil, http.StatusForbidden)

	if revoked := do(http.MethodPost, "/tokens/"+id+"/revoke", admin, nil, http.StatusOK); revoked["status"] != "revoked" {
		t.Errorf("revoked token = %v", revoked)
	}
	do(http.MethodPost, "/tokens/"+id+"/revoke", admin, nil, http.StatusConflict)
	do(http.MethodPost, "/tokens/"+uuid.NewString()+"/revoke", admin, nil, http.StatusNotFound)
}
