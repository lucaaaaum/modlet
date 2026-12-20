package handlers

import (
	"context"
	"fmt"
	"modlet/internal/application/access"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"net/http"
	"strings"
	"time"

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
		Description: "An API token issued through POST /tokens or the `token create` command. Each operation lists, as its scope, the permission the token's group needs.",
	}
	config.Security = []map[string][]string{{bearerScheme: {}}}
}

// requirePermission declares the permission an operation needs as the scope of
// its bearer security, where OpenAPI 3.1 lets an HTTP scheme name the roles it
// requires, so the spec shows it and RequireToken enforces it.
func requirePermission(permission domainaccess.Permission) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.Security = []map[string][]string{{bearerScheme: {string(permission)}}}
	}
}

// Authenticator returns the token a secret belongs to, and nil when it belongs
// to no valid token.
type Authenticator func(context.Context, string) (*access.AuthenticatedToken, error)

// RequireToken rejects requests without a valid token with the same 401
// whatever the reason, so a caller can't learn whether a token exists, expired
// or was revoked, and those whose token lacks the operation's permission with a
// 403. The docs and the spec aren't operations, so they stay open.
func RequireToken(api huma.API, authenticate Authenticator) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if !requiresToken(ctx.Operation()) {
			next(ctx)
			return
		}
		secret, ok := bearerToken(ctx.Header("Authorization"))
		if !ok {
			rejectUnauthenticated(api, ctx)
			return
		}
		authenticated, err := authenticate(ctx.Context(), secret)
		if err != nil {
			log.Error("authenticating a request failed", "error", err)
			huma.WriteErr(api, ctx, http.StatusInternalServerError, "Internal server error")
			return
		}
		if authenticated == nil {
			rejectUnauthenticated(api, ctx)
			return
		}
		for _, required := range requiredPermissions(ctx.Operation()) {
			if !authenticated.Permissions.Allows(required) {
				huma.WriteErr(api, ctx, http.StatusForbidden, fmt.Sprintf("The token's group lacks the %s permission", required))
				return
			}
		}
		next(huma.WithContext(ctx, access.WithCaller(ctx.Context(), authenticated.Permissions)))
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

func rejectUnauthenticated(api huma.API, ctx huma.Context) {
	ctx.SetHeader("WWW-Authenticate", "Bearer")
	huma.WriteErr(api, ctx, http.StatusUnauthorized, "A valid token is required")
}

func requiredPermissions(operation *huma.Operation) []domainaccess.Permission {
	var permissions []domainaccess.Permission
	for _, requirement := range operation.Security {
		for _, scope := range requirement[bearerScheme] {
			permissions = append(permissions, domainaccess.Permission(scope))
		}
	}
	return permissions
}

// TokenAuthenticator checks tokens in a read transaction of their own, since
// the middleware runs before the operation's unit of work, and records each
// use of a valid token in usage, which writes it later.
func TokenAuthenticator(manager *uow.Manager, usage *access.TokenUsage) Authenticator {
	return func(ctx context.Context, secret string) (*access.AuthenticatedToken, error) {
		var authenticated *access.AuthenticatedToken
		err := manager.Read(ctx, func(ctx context.Context) error {
			client, err := uow.Client(ctx)
			if err != nil {
				return err
			}
			authenticated, err = access.Authenticate(ctx, client, secret)
			return err
		})
		if authenticated != nil {
			usage.Record(authenticated.Id, time.Now())
		}
		return authenticated, err
	}
}
