package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"modlet/ent"
	"modlet/internal/application/uow"
	"net/http"

	"charm.land/log/v2"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type router struct {
	group   *gin.RouterGroup
	manager *uow.Manager
	run     func(*uow.Manager, context.Context, func(context.Context) error) error
}

func newReadWriteRouters(group *gin.RouterGroup, manager *uow.Manager) (router, router) {
	read := router{group, manager, (*uow.Manager).Read}
	write := router{group, manager, (*uow.Manager).Write}
	return read, write
}

type operation[Input, Output any] func(context.Context, *Input) (*Output, error)

type method func(string, ...gin.HandlerFunc) gin.IRoutes

func get[Input, Output any](router router, path string, operation operation[Input, Output]) {
	register(router, router.group.GET, path, http.StatusOK, operation)
}

func register[Input, Output any](router router, method method, path string, status int, operation operation[Input, Output]) {
	method(path, func(c *gin.Context) {
		input := new(Input)
		if err := bind(c, input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var output *Output
		err := router.run(router.manager, c.Request.Context(), func(ctx context.Context) error {
			var err error
			output, err = operation(ctx, input)
			return err
		})
		if err != nil {
			writeError(c, err)
			return
		}
		c.JSON(status, output)
	})
}

// bind fills input from the path, the query and the JSON body before
// validating it once, since gin's per-source binders would each reject fields
// that belong to another source.
func bind(c *gin.Context, input any) error {
	params := make(map[string][]string, len(c.Params))
	for _, param := range c.Params {
		params[param.Key] = []string{param.Value}
	}
	if err := binding.MapFormWithTag(input, params, "uri"); err != nil {
		return err
	}
	if err := binding.MapFormWithTag(input, c.Request.URL.Query(), "form"); err != nil {
		return err
	}
	if c.Request.ContentLength != 0 {
		if err := json.NewDecoder(c.Request.Body).Decode(input); err != nil {
			return err
		}
	}
	return binding.Validator.ValidateStruct(input)
}

func writeError(c *gin.Context, err error) {
	var statusErr *statusError
	switch {
	case errors.As(err, &statusErr):
		c.JSON(statusErr.status, gin.H{"error": statusErr.message})
	case ent.IsNotFound(err):
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	case ent.IsValidationError(err), ent.IsConstraintError(err):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Error("request failed", "method", c.Request.Method, "path", c.FullPath(), "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

type statusError struct {
	status  int
	message string
}

func (e *statusError) Error() string {
	return e.message
}

func notFound(message string) error {
	return &statusError{http.StatusNotFound, message}
}

func post[Input, Output any](router router, path string, operation operation[Input, Output]) {
	register(router, router.group.POST, path, http.StatusCreated, operation)
}
