package handlers

import (
	"context"
	"modlet/ent"
	"modlet/ent/group"
	"modlet/ent/token"
	"modlet/internal/application/access"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"net/http"
	"slices"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type GroupHandler struct {
	uow *uow.Manager
}

func NewGroupHandler(uow *uow.Manager) *GroupHandler {
	return &GroupHandler{
		uow: uow,
	}
}

func (h *GroupHandler) MapEndpoints(api huma.API) {
	groups := huma.NewGroup(api, "/groups")
	groups.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Groups")
	})
	read, write := newReadWriteRouters(groups, h.uow, domainaccess.ResourceGroups)
	post(write, "", h.AddGroup, func(o *huma.Operation) {
		o.Summary = "Add a new permission group"
		o.Description = "Creates a group of permissions that tokens can belong to. The requesting token must have every permission it grants."
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "", h.ListGroups, func(o *huma.Operation) {
		o.Summary = "List all permission groups"
		o.Description = "Lists every group, built-in ones included, newest first."
	})
	get(read, "/{id}", h.GetGroupById, func(o *huma.Operation) {
		o.Summary = "Get a permission group by ID"
		o.Description = "Retrieves a group by its unique identifier."
	})
	patch(write, "/{id}", h.UpdateGroup, func(o *huma.Operation) {
		o.Summary = "Update a permission group"
		o.Description = "Changes a group's description or permissions, for every token in it at once. Built-in groups can't be changed, and the requesting token must have every permission the group grants, before and after."
	})
	del(write, "/{id}", h.DeleteGroup, func(o *huma.Operation) {
		o.Summary = "Delete a permission group"
		o.Description = "Deletes a group no token belongs to, revoked ones included. Built-in groups can't be deleted."
		o.DefaultStatus = http.StatusNoContent
	})
}

type AddGroupRequest struct {
	Body struct {
		Name        string                    `json:"name" minLength:"1" maxLength:"100" pattern:"^[a-z0-9][a-z0-9_-]*$" doc:"Unique name of the group"`
		Description string                    `json:"description,omitempty" maxLength:"500" doc:"Free-text description of the group"`
		Permissions []domainaccess.Permission `json:"permissions" enum:"reports:read,reviews:read,providers:read,profiles:read,mcp_servers:read,webhooks:read,tokens:read,groups:read,settings:read,reports:write,providers:write,profiles:write,mcp_servers:write,webhooks:write,tokens:write,groups:write,settings:write" doc:"What the group's tokens may do, as resource:action; writing a resource includes reading it"`
	}
}

type GroupResponse struct {
	Body *access.GroupDto
}

func (h *GroupHandler) AddGroup(ctx context.Context, request *AddGroupRequest) (*GroupResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	permissions := distinctPermissions(request.Body.Permissions)
	if err := requireCallerCovers(ctx, permissions); err != nil {
		return nil, err
	}
	newGroup, err := client.Group.Create().
		SetName(request.Body.Name).
		SetDescription(request.Body.Description).
		SetPermissions(permissions).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return &GroupResponse{Body: access.ToGroupDto(newGroup)}, nil
}

// distinctPermissions keeps the first mention of each permission, and returns
// an empty list rather than nil, which ent would store as no change.
func distinctPermissions(permissions []domainaccess.Permission) domainaccess.Permissions {
	distinct := domainaccess.Permissions{}
	for _, permission := range permissions {
		if !slices.Contains(distinct, permission) {
			distinct = append(distinct, permission)
		}
	}
	return distinct
}

func (h *GroupHandler) ListGroups(ctx context.Context, request *PageRequest) (*PageResponse[*access.GroupDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.Group.Query()
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	groups, err := query.
		Order(group.ByID(entsql.OrderDesc())).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	groupDtos := make([]*access.GroupDto, len(groups))
	for i, groupEntity := range groups {
		groupDtos[i] = access.ToGroupDto(groupEntity)
	}
	return &PageResponse[*access.GroupDto]{
		Body: PageBody[*access.GroupDto]{
			TotalCount: totalCount,
			Items:      groupDtos,
		},
	}, nil
}

type GroupByIdRequest struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the group (UUIDv7)"`
}

func (h *GroupHandler) GetGroupById(ctx context.Context, request *GroupByIdRequest) (*GroupResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	groupEntity, err := client.Group.Get(ctx, request.Id)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Group not found")
	}
	if err != nil {
		return nil, err
	}

	return &GroupResponse{Body: access.ToGroupDto(groupEntity)}, nil
}

type UpdateGroupRequest struct {
	Id   uuid.UUID `path:"id" doc:"Unique identifier of the group (UUIDv7)"`
	Body struct {
		Description *string                    `json:"description,omitempty" maxLength:"500" doc:"Free-text description of the group"`
		Permissions *[]domainaccess.Permission `json:"permissions,omitempty" enum:"reports:read,reviews:read,providers:read,profiles:read,mcp_servers:read,webhooks:read,tokens:read,groups:read,settings:read,reports:write,providers:write,profiles:write,mcp_servers:write,webhooks:write,tokens:write,groups:write,settings:write" doc:"What the group's tokens may do, replacing its list"`
	}
}

func (h *GroupHandler) UpdateGroup(ctx context.Context, request *UpdateGroupRequest) (*GroupResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	groupEntity, err := changeableGroup(ctx, client, request.Id)
	if err != nil {
		return nil, err
	}
	update := client.Group.UpdateOne(groupEntity).
		SetNillableDescription(request.Body.Description)
	if request.Body.Permissions != nil {
		permissions := distinctPermissions(*request.Body.Permissions)
		if err := requireCallerCovers(ctx, permissions); err != nil {
			return nil, err
		}
		update.SetPermissions(permissions)
	}
	updatedGroup, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}

	return &GroupResponse{Body: access.ToGroupDto(updatedGroup)}, nil
}

// changeableGroup loads a group the requesting token may change: a custom one,
// granting nothing the token lacks, so it can't strip permissions it couldn't
// give back.
func changeableGroup(ctx context.Context, client *ent.Client, id uuid.UUID) (*ent.Group, error) {
	groupEntity, err := client.Group.Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Group not found")
	}
	if err != nil {
		return nil, err
	}
	if groupEntity.Builtin {
		return nil, huma.Error409Conflict("built-in groups can't be changed or deleted")
	}
	if err := requireCallerCovers(ctx, access.GroupPermissions(groupEntity)); err != nil {
		return nil, err
	}
	return groupEntity, nil
}

func (h *GroupHandler) DeleteGroup(ctx context.Context, request *GroupByIdRequest) (*struct{}, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	groupEntity, err := changeableGroup(ctx, client, request.Id)
	if err != nil {
		return nil, err
	}
	inUse, err := client.Token.Query().Where(token.GroupID(groupEntity.ID)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if inUse {
		return nil, huma.Error409Conflict("tokens still belong to the group, revoked ones included")
	}
	if err := client.Group.DeleteOne(groupEntity).Exec(ctx); err != nil {
		return nil, err
	}

	return &struct{}{}, nil
}
