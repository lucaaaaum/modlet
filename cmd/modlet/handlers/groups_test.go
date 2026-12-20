package handlers

import (
	"encoding/json"
	"modlet/ent"
	"modlet/ent/group"
	"modlet/internal/application/access"
	domainaccess "modlet/internal/domain/access"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
)

func TestPermissionEnumsListEveryPermission(t *testing.T) {
	want := strings.Join(domainaccess.Permission("").Values(), ",")
	for _, field := range []reflect.StructField{
		fieldOf(t, reflect.TypeOf(AddGroupRequest{}.Body), "Permissions"),
		fieldOf(t, reflect.TypeOf(UpdateGroupRequest{}.Body), "Permissions"),
	} {
		if got := field.Tag.Get("enum"); got != want {
			t.Errorf("enum = %q, want %q", got, want)
		}
	}
}

func fieldOf(t *testing.T, structType reflect.Type, name string) reflect.StructField {
	t.Helper()
	field, ok := structType.FieldByName(name)
	if !ok {
		t.Fatalf("%s has no field %s", structType, name)
	}
	return field
}

// groupsApi serves tokens and groups behind the real token check, and issues
// a token in each group named, as a caller would hold it.
func groupsApi(t *testing.T, groups ...string) (*ent.Client, humatest.TestAPI, map[string]string) {
	t.Helper()
	client, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	api.UseMiddleware(RequireToken(api, TokenAuthenticator(manager, access.NewTokenUsage())))
	NewTokenHandler(manager).MapEndpoints(api)
	NewGroupHandler(manager).MapEndpoints(api)

	headers := map[string]string{}
	for _, name := range groups {
		groupEntity := client.Group.Query().Where(group.Name(name)).OnlyX(t.Context())
		_, secret, err := access.IssueToken(t.Context(), client, "caller-"+name, groupEntity, domainaccess.Expiration{Never: true})
		if err != nil {
			t.Fatal(err)
		}
		headers[name] = "Authorization: Bearer " + secret
	}
	return client, api, headers
}

func TestBuiltinGroups(t *testing.T) {
	_, api, headers := groupsApi(t, domainaccess.GroupAdministrator)

	response := api.Get("/groups", headers[domainaccess.GroupAdministrator])
	if response.Code != http.StatusOK {
		t.Fatalf("GET /groups = %d: %s", response.Code, response.Body)
	}
	var page PageBody[access.GroupDto]
	json.Unmarshal(response.Body.Bytes(), &page)
	found := map[string]access.GroupDto{}
	for _, item := range page.Items {
		found[item.Name] = item
	}
	for name, permissions := range domainaccess.BuiltinGroups {
		got, ok := found[name]
		if !ok || !got.Builtin || !slices.Equal(got.Permissions, permissions) {
			t.Errorf("group %s = %+v, want built in with %v", name, got, permissions)
		}
	}

	administrator := found[domainaccess.GroupAdministrator]
	path := "/groups/" + administrator.Id.String()
	if response := api.Patch(path, headers[domainaccess.GroupAdministrator], map[string]any{"description": "mine"}); response.Code != http.StatusConflict {
		t.Errorf("PATCH a built-in group = %d, want 409", response.Code)
	}
	if response := api.Delete(path, headers[domainaccess.GroupAdministrator]); response.Code != http.StatusConflict {
		t.Errorf("DELETE a built-in group = %d, want 409", response.Code)
	}
}

func TestTokensOnlyHandOutWhatTheyHave(t *testing.T) {
	client, api, headers := groupsApi(t, domainaccess.GroupAdministrator, domainaccess.GroupMaintenance, domainaccess.GroupModeration)
	admin, maintenance, moderation := headers[domainaccess.GroupAdministrator], headers[domainaccess.GroupMaintenance], headers[domainaccess.GroupModeration]
	issue := func(header, name, group string) int {
		t.Helper()
		return api.Post("/tokens", header, map[string]any{"name": name, "group": group, "never_expires": true}).Code
	}

	if code := issue(moderation, "forum", domainaccess.GroupModeration); code != http.StatusForbidden {
		t.Errorf("moderation issuing a token = %d, want 403: it can't write tokens", code)
	}
	if code := issue(admin, "token-keeper", "unknown"); code != http.StatusUnprocessableEntity {
		t.Errorf("an unknown group = %d, want 422", code)
	}

	response := api.Post("/groups", admin, map[string]any{"name": "token-keeper", "permissions": []string{"tokens:write", "groups:write", "reports:write", "reviews:read"}})
	if response.Code != http.StatusCreated {
		t.Fatalf("POST /groups = %d: %s", response.Code, response.Body)
	}
	var keeperGroup access.GroupDto
	json.Unmarshal(response.Body.Bytes(), &keeperGroup)
	response = api.Post("/tokens", admin, map[string]any{"name": "keeper", "group": "token-keeper", "never_expires": true})
	var keeperToken access.IssuedTokenDto
	json.Unmarshal(response.Body.Bytes(), &keeperToken)
	if keeperToken.Group != "token-keeper" {
		t.Fatalf("issued token = %+v, want it in token-keeper", keeperToken)
	}
	keeper := "Authorization: Bearer " + keeperToken.Token

	if code := issue(keeper, "forum", domainaccess.GroupModeration); code != http.StatusCreated {
		t.Errorf("issuing a group it covers = %d, want 201", code)
	}
	if code := issue(keeper, "root", domainaccess.GroupAdministrator); code != http.StatusForbidden {
		t.Errorf("issuing the administrator = %d, want 403", code)
	}
	if code := api.Post("/groups", keeper, map[string]any{"name": "wider", "permissions": []string{"providers:write"}}).Code; code != http.StatusForbidden {
		t.Errorf("creating a group with a permission it lacks = %d, want 403", code)
	}
	if code := api.Post("/groups", keeper, map[string]any{"name": "narrower", "permissions": []string{"reports:read", "tokens:read"}}).Code; code != http.StatusCreated {
		t.Errorf("creating a group within its permissions = %d, want 201", code)
	}
	if code := api.Patch("/groups/"+keeperGroup.Id.String(), keeper, map[string]any{"permissions": []string{"tokens:write", "groups:write", "settings:write"}}).Code; code != http.StatusForbidden {
		t.Errorf("widening its own group = %d, want 403", code)
	}

	adminToken := client.Token.Query().WithGroup().AllX(t.Context())
	for _, tokenEntity := range adminToken {
		if tokenEntity.Edges.Group.Name != domainaccess.GroupAdministrator {
			continue
		}
		if code := api.Post("/tokens/"+tokenEntity.ID.String()+"/revoke", keeper).Code; code != http.StatusForbidden {
			t.Errorf("revoking an administrator's token = %d, want 403", code)
		}
	}
	if code := issue(maintenance, "auditor", domainaccess.GroupRead); code != http.StatusForbidden {
		t.Errorf("maintenance issuing a token = %d, want 403: it only reads tokens", code)
	}
	if code := api.Get("/tokens", maintenance).Code; code != http.StatusOK {
		t.Errorf("maintenance listing tokens = %d, want 200", code)
	}
}

func TestDeletingAGroup(t *testing.T) {
	_, api, headers := groupsApi(t, domainaccess.GroupAdministrator)
	admin := headers[domainaccess.GroupAdministrator]
	create := func(name string) string {
		t.Helper()
		response := api.Post("/groups", admin, map[string]any{"name": name, "permissions": []string{"reviews:read", "reviews:read"}})
		var created access.GroupDto
		json.Unmarshal(response.Body.Bytes(), &created)
		if response.Code != http.StatusCreated || !slices.Equal(created.Permissions, domainaccess.Permissions{"reviews:read"}) {
			t.Fatalf("POST /groups = %d: %s", response.Code, response.Body)
		}
		return created.Id.String()
	}
	used, unused := create("used"), create("unused")
	api.Post("/tokens", admin, map[string]any{"name": "bot", "group": "used", "never_expires": true})

	if code := api.Delete("/groups/"+used, admin).Code; code != http.StatusConflict {
		t.Errorf("deleting a group in use = %d, want 409", code)
	}
	if code := api.Delete("/groups/"+unused, admin).Code; code != http.StatusNoContent {
		t.Errorf("deleting an unused group = %d, want 204", code)
	}
	if code := api.Get("/groups/"+unused, admin).Code; code != http.StatusNotFound {
		t.Errorf("a deleted group = %d, want 404", code)
	}
	if code := api.Post("/groups", admin, map[string]any{"name": "bad", "permissions": []string{"reviews:write"}}).Code; code != http.StatusUnprocessableEntity {
		t.Errorf("an unknown permission = %d, want 422", code)
	}
}

func TestTokensShowTheirLastUse(t *testing.T) {
	client, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	usage := access.NewTokenUsage()
	api.UseMiddleware(RequireToken(api, TokenAuthenticator(manager, usage)))
	NewTokenHandler(manager).MapEndpoints(api)
	administrator := client.Group.Query().Where(group.Name(domainaccess.GroupAdministrator)).OnlyX(t.Context())
	tokenEntity, secret, err := access.IssueToken(t.Context(), client, "admin", administrator, domainaccess.Expiration{Never: true})
	if err != nil {
		t.Fatal(err)
	}
	header := "Authorization: Bearer " + secret
	path := "/tokens/" + tokenEntity.ID.String()

	var before access.TokenDto
	json.Unmarshal(api.Get(path, header).Body.Bytes(), &before)
	if before.LastUsedAt != nil {
		t.Errorf("last_used_at = %v before any flush, want none", before.LastUsedAt)
	}
	api.Get(path, "Authorization: Bearer modlet_unknown")

	if err := usage.Flush(t.Context(), manager); err != nil {
		t.Fatalf("Flush() error = %v", err)
	}
	var after access.TokenDto
	json.Unmarshal(api.Get(path, header).Body.Bytes(), &after)
	if after.LastUsedAt == nil || time.Since(*after.LastUsedAt) > time.Minute {
		t.Errorf("last_used_at = %v, want the request just made", after.LastUsedAt)
	}
}

func TestGroupsThroughTheAPI(t *testing.T) {
	client, api, headers := groupsApi(t, domainaccess.GroupAdministrator, domainaccess.GroupRead)
	admin, reader := headers[domainaccess.GroupAdministrator], headers[domainaccess.GroupRead]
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

	created := do(http.MethodPost, "/groups", admin, map[string]any{"name": "auditors", "permissions": []string{"reports:read"}}, http.StatusCreated)
	id := created["id"].(string)
	if got := do(http.MethodGet, "/groups/"+id, reader, nil, http.StatusOK); got["name"] != "auditors" {
		t.Errorf("GET /groups/%s = %v", id, got)
	}
	do(http.MethodGet, "/groups/"+uuid.NewString(), admin, nil, http.StatusNotFound)

	updated := do(http.MethodPatch, "/groups/"+id, admin, map[string]any{"description": "read reports", "permissions": []string{"reports:read", "reviews:read"}}, http.StatusOK)
	if updated["description"] != "read reports" {
		t.Errorf("PATCH /groups/%s = %v", id, updated)
	}
	do(http.MethodPatch, "/groups/"+uuid.NewString(), admin, map[string]any{"description": "x"}, http.StatusNotFound)
	builtin := client.Group.Query().Where(group.Name(domainaccess.GroupRead)).OnlyX(t.Context())
	do(http.MethodPatch, "/groups/"+builtin.ID.String(), admin, map[string]any{"description": "x"}, http.StatusConflict)

	do(http.MethodDelete, "/groups/"+id, admin, nil, http.StatusNoContent)
	do(http.MethodDelete, "/groups/"+id, admin, nil, http.StatusNotFound)
}
