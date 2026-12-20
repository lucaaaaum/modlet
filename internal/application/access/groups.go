package access

import (
	"context"
	"modlet/ent"
	domainaccess "modlet/internal/domain/access"
)

// GroupPermissions is what a group grants: a built-in group's come from the
// code, whatever its row holds.
func GroupPermissions(entity *ent.Group) domainaccess.Permissions {
	if entity.Builtin {
		return domainaccess.BuiltinGroups[entity.Name]
	}
	return entity.Permissions
}

type callerKey struct{}

// WithCaller records the permissions of the token behind a request, so the
// operations that hand permissions out can refuse more than it has.
func WithCaller(ctx context.Context, permissions domainaccess.Permissions) context.Context {
	return context.WithValue(ctx, callerKey{}, permissions)
}

// Caller returns the permissions WithCaller recorded, and none when the request
// carried no token.
func Caller(ctx context.Context) domainaccess.Permissions {
	permissions, _ := ctx.Value(callerKey{}).(domainaccess.Permissions)
	return permissions
}
