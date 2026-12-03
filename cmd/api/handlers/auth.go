package handlers

import (
	"context"
	"modlet/internal/application/access"
	"modlet/internal/application/uow"
	"net/http"
	"strings"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"
)

const bearerScheme = "bearer"

// DeclareTokenSecurity makes every operation require a token in the OpenAPI
// spec, which RequireToken then enforces.
func DeclareTokenSecurity(config *huma.Config) {
	if config.Components.SecuritySchemes == nil {
		config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	config.Components.SecuritySchemes[bearerScheme] = &huma.SecurityScheme{
		Type:        "http",
		Scheme:      "bearer",
		Description: "An API token issued through POST /tokens or the `token create` command.",
	}
	config.Security = []map[string][]string{{bearerScheme: {}}}
}

// RequireToken rejects requests without a valid token with the same 401
// whatever the reason, so a caller can't learn whether a token exists, expired
// or was revoked. The docs and the spec aren't operations, so they stay open.
func RequireToken(api huma.API, authenticate func(context.Context, string) (bool, error)) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if !requiresToken(ctx.Operation()) {
			next(ctx)
			return
		}
		if secret, ok := bearerToken(ctx.Header("Authorization")); ok {
			valid, err := authenticate(ctx.Context(), secret)
			if err != nil {
				log.Error("authenticating a request failed", "error", err)
				huma.WriteErr(api, ctx, http.StatusInternalServerError, "Internal server error")
				return
			}
			if valid {
				next(ctx)
				return
			}
		}
		ctx.SetHeader("WWW-Authenticate", "Bearer")
		huma.WriteErr(api, ctx, http.StatusUnauthorized, "A valid token is required")
	}
}

// requiresToken follows OpenAPI: an operation inherits the API's security
// unless it declares an empty list of its own.
func requiresToken(operation *huma.Operation) bool {
	return operation.Security == nil || len(operation.Security) > 0
}

func bearerToken(header string) (string, bool) {
	scheme, secret, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || secret == "" {
		return "", false
	}
	return secret, true
}

// TokenAuthenticator checks tokens in a read transaction of their own, since
// the middleware runs before the operation's unit of work.
func TokenAuthenticator(manager *uow.Manager) func(context.Context, string) (bool, error) {
	return func(ctx context.Context, secret string) (bool, error) {
		var valid bool
		err := manager.Read(ctx, func(ctx context.Context) error {
			client, err := uow.Client(ctx)
			if err != nil {
				return err
			}
			valid, err = access.Authenticate(ctx, client, secret)
			return err
		})
		return valid, err
	}
}
