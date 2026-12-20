package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"modlet/internal/application/system"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
)

type SystemHandler struct {
	uow        *uow.Manager
	configured system.Configured
}

func NewSystemHandler(uow *uow.Manager, configured system.Configured) *SystemHandler {
	return &SystemHandler{uow: uow, configured: configured}
}

type SystemSettingsResponse struct {
	Body *system.SystemSettingsDto
}

type UpdateSystemSettingsRequest struct {
	Body system.SystemSettingsChangesDto
}

func (h *SystemHandler) MapEndpoints(api huma.API) {
	systemGroup := huma.NewGroup(api, "/system")
	systemGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "System")
	})
	read, write := newReadWriteRouters(systemGroup, h.uow, domainaccess.ResourceSettings)
	get(read, "/settings", h.GetSettings, func(o *huma.Operation) {
		o.Summary = "Get the system settings"
		o.Description = "Shows the settings in force, grouped as in the configuration file, each with whether the configuration file or the environment locks it."
	})
	patch(write, "/settings", h.UpdateSettings, func(o *huma.Operation) {
		o.Summary = "Change the system settings"
		o.Description = "Changes settings; those left out stay as they are. Changing a setting the configuration file or the environment sets answers 409, and nothing is changed. Reports already registered keep the setup they were registered with."
		o.Errors = append(o.Errors, http.StatusConflict, http.StatusUnprocessableEntity)
	})
}

func (h *SystemHandler) GetSettings(ctx context.Context, _ *struct{}) (*SystemSettingsResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	return &SystemSettingsResponse{Body: system.FromSettings(settings, h.configured)}, nil
}

func (h *SystemHandler) UpdateSettings(ctx context.Context, request *UpdateSystemSettingsRequest) (*SystemSettingsResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := system.Update(ctx, client, h.configured, request.Body.Changes())
	var locked *system.LockedError
	if errors.As(err, &locked) {
		return nil, huma.Error409Conflict(locked.Error())
	}
	if err != nil {
		return nil, err
	}
	return &SystemSettingsResponse{Body: system.FromSettings(settings, h.configured)}, nil
}
