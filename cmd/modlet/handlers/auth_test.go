package handlers

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"modlet/internal/application/access"
	domainaccess "modlet/internal/domain/access"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
)

func TestRequireToken(t *testing.T) {
	authenticate := func(_ context.Context, secret string) (*access.AuthenticatedToken, error) {
		switch secret {
		case "modlet_valid":
			return &access.AuthenticatedToken{Permissions: domainaccess.Permissions{"reports:write"}}, nil
		case "modlet_broken":
			return nil, errors.New("database down")
		default:
			return nil, nil
		}
	}
	_, api := humatest.New(t)
	api.UseMiddleware(RequireToken(api, authenticate))
	type output struct{ Body string }
	answer := func(context.Context, *struct{}) (*output, error) { return &output{Body: "ok"}, nil }
	huma.Get(api, "/private", answer)
	huma.Get(api, "/reports", answer, requirePermission("reports:read"))
	huma.Get(api, "/tokens", answer, requirePermission("tokens:read"))
	huma.Register(api, huma.Operation{Method: http.MethodGet, Path: "/public", Security: []map[string][]string{}}, answer)

	tests := []struct {
		name   string
		path   string
		header string
		want   int
	}{
		{"valid token", "/private", "Authorization: Bearer modlet_valid", http.StatusOK},
		{"scheme in another case", "/private", "Authorization: bearer modlet_valid", http.StatusOK},
		{"unknown token", "/private", "Authorization: Bearer modlet_unknown", http.StatusUnauthorized},
		{"no header", "/private", "", http.StatusUnauthorized},
		{"another scheme", "/private", "Authorization: Basic modlet_valid", http.StatusUnauthorized},
		{"empty token", "/private", "Authorization: Bearer ", http.StatusUnauthorized},
		{"failing lookup", "/private", "Authorization: Bearer modlet_broken", http.StatusInternalServerError},
		{"public operation", "/public", "", http.StatusOK},
		{"a permission the group has", "/reports", "Authorization: Bearer modlet_valid", http.StatusOK},
		{"a permission the group lacks", "/tokens", "Authorization: Bearer modlet_valid", http.StatusForbidden},
		{"a permission without a token", "/tokens", "", http.StatusUnauthorized},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var args []any
			if test.header != "" {
				args = append(args, test.header)
			}
			response := api.Get(test.path, args...)
			if response.Code != test.want {
				t.Errorf("status = %d, want %d", response.Code, test.want)
			}
			if test.want == http.StatusUnauthorized && response.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Errorf("WWW-Authenticate = %q, want Bearer", response.Header().Get("WWW-Authenticate"))
			}
		})
	}
}
