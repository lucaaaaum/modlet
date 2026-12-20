package handlers

import (
	"context"
	"errors"
	"fmt"
	"modlet/ent"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"

	"charm.land/log/v2"
	"entgo.io/ent/dialect/sql/sqlgraph"
	"github.com/danielgtaylor/huma/v2"
)

type router struct {
	group      *huma.Group
	manager    *uow.Manager
	run        func(*uow.Manager, context.Context, func(context.Context) error) error
	permission domainaccess.Permission
}

// newReadWriteRouters ties writing to the resource's write permission, so an
// operation can't be registered without the permission it needs.
func newReadWriteRouters(group *huma.Group, manager *uow.Manager, resource domainaccess.Resource) (router, router) {
	read := router{group, manager, (*uow.Manager).Read, domainaccess.NewPermission(resource, domainaccess.ActionRead)}
	write := router{group, manager, (*uow.Manager).Write, domainaccess.NewPermission(resource, domainaccess.ActionWrite)}
	return read, write
}

type operation[Input, Output any] func(context.Context, *Input) (*Output, error)

type method[Input, Output any] func(huma.API, string, func(context.Context, *Input) (*Output, error), ...func(*huma.Operation))

func get[Input, Output any](router router, path string, operation operation[Input, Output], modifiers ...func(*huma.Operation)) {
	register(router, huma.Get[Input, Output], path, operation, modifiers)
}

func register[Input, Output any](router router, method method[Input, Output], path string, operation operation[Input, Output], modifiers []func(*huma.Operation)) {
	method(router.group, path, func(ctx context.Context, input *Input) (*Output, error) {
		var output *Output
		err := router.run(router.manager, ctx, func(ctx context.Context) error {
			var err error
			output, err = operation(ctx, input)
			return err
		})
		if err != nil {
			return nil, toStatusError(err)
		}
		return output, nil
	}, append([]func(*huma.Operation){requirePermission(router.permission)}, modifiers...)...)
}

func toStatusError(err error) error {
	var statusErr huma.StatusError
	var validationErr *ent.ValidationError
	switch {
	case errors.As(err, &statusErr):
		return statusErr
	case ent.IsNotFound(err):
		return huma.Error404NotFound("Resource not found")
	case errors.As(err, &validationErr):
		return huma.Error422UnprocessableEntity(validationMessage(validationErr))
	case sqlgraph.IsUniqueConstraintError(err):
		return huma.Error409Conflict("Resource already exists")
	case ent.IsConstraintError(err):
		return huma.Error422UnprocessableEntity("Referenced resource does not exist")
	default:
		log.Error("operation failed", "error", err)
		return huma.Error500InternalServerError("Internal server error")
	}
}

func validationMessage(err *ent.ValidationError) string {
	// ent wraps the validator's error in a message naming its own entity types, which tells clients about our ORM rather than their request.
	cause := errors.Unwrap(errors.Unwrap(err))
	if cause == nil {
		return fmt.Sprintf("Invalid field %q", err.Name)
	}
	return fmt.Sprintf("Invalid field %q: %v", err.Name, cause)
}

func post[Input, Output any](router router, path string, operation operation[Input, Output], modifiers ...func(*huma.Operation)) {
	register(router, huma.Post[Input, Output], path, operation, modifiers)
}

func patch[Input, Output any](router router, path string, operation operation[Input, Output], modifiers ...func(*huma.Operation)) {
	register(router, huma.Patch[Input, Output], path, operation, modifiers)
}

func del[Input, Output any](router router, path string, operation operation[Input, Output], modifiers ...func(*huma.Operation)) {
	register(router, huma.Delete[Input, Output], path, operation, modifiers)
}
