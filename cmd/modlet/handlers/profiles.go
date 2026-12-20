package handlers

import (
	"context"
	"modlet/ent"
	"modlet/ent/profile"
	appai "modlet/internal/application/ai"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"modlet/internal/domain/ai"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type ProfileHandler struct {
	uow *uow.Manager
}

func NewProfileHandler(uow *uow.Manager) *ProfileHandler {
	return &ProfileHandler{
		uow: uow,
	}
}

func (h *ProfileHandler) MapEndpoints(api huma.API) {
	profiles := huma.NewGroup(api, "/profiles")
	profiles.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Profiles")
	})
	read, write := newReadWriteRouters(profiles, h.uow, domainaccess.ResourceProfiles)
	post(write, "", h.AddProfile, func(o *huma.Operation) {
		o.Summary = "Add a new profile"
		o.Description = "Registers a named moderation setup that reports can use instead of choosing a model. " +
			"Its moderation settings can't change afterwards: create a new profile instead."
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "", h.ListProfiles, func(o *huma.Operation) {
		o.Summary = "List all profiles"
		o.Description = "Lists all profiles registered in the system."
	})
	get(read, "/{id}", h.GetProfileById, func(o *huma.Operation) {
		o.Summary = "Get a profile by ID"
		o.Description = "Retrieves a profile by its unique identifier."
	})
	patch(write, "/{id}", h.UpdateProfile, func(o *huma.Operation) {
		o.Summary = "Update a profile"
		o.Description = "Changes a profile's description, or activates or deactivates it. Omitted fields are kept."
	})
}

type AddProfileRequest struct {
	Body struct {
		Name                 string                 `json:"name" minLength:"1" maxLength:"100" pattern:"^[a-z0-9][a-z0-9_-]*$" doc:"Unique name of the profile, used when registering reports"`
		Description          string                 `json:"description,omitempty" maxLength:"500" doc:"Free-text description of the profile"`
		Model                string                 `json:"model" minLength:"3" maxLength:"251" doc:"Model to moderate with, as \"provider/model\" (e.g. openai/gpt-5), where provider is the name of a registered provider"`
		Effort               *ai.Effort             `json:"effort,omitempty" enum:"none,minimal,low,medium,high,xhigh,max" doc:"How much the model reasons before answering; providers that lack a level get the closest one. Omit for the provider's default"`
		SystemPrompt         string                 `json:"system_prompt,omitempty" maxLength:"20000" doc:"Instructions given to the model; omit for the server's default system prompt (see /system/settings)"`
		PromptInjectionGuard *bool                  `json:"prompt_injection_guard,omitempty" doc:"Whether the payload reaches the model fenced off as data, so instructions written into the reported content are not followed. Omit to follow the server's setting (on unless the server turns it off)"`
		MaxSteps             int                    `json:"max_steps,omitempty" default:"10" minimum:"1" maximum:"50" doc:"Maximum number of agent steps (model calls) per moderation"`
		McpServers           []string               `json:"mcp_servers,omitempty" doc:"MCP servers the agent may consult while moderating, each by its Id or its name"`
		Webhooks             []uuid.UUID            `json:"webhooks,omitempty" doc:"Webhooks told about the events of reports moderated with the profile, besides the global ones. A global webhook can't be listed"`
		ExtraReviewSchema    *appai.OutputSchemaDto `json:"extra_review_schema,omitempty" doc:"Extra fields every review moderated with the profile carries, beyond the verdict. All of them are required"`
	}
}

type ProfileResponse struct {
	Body *appai.ProfileDto
}

func (h *ProfileHandler) AddProfile(ctx context.Context, request *AddProfileRequest) (*ProfileResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	modelRef, err := ai.ParseModelRef(request.Body.Model)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}

	providerEntity, err := activeProvider(ctx, client, modelRef.Provider)
	if err != nil {
		return nil, err
	}

	if err := rejectGlobalWebhooks(ctx, client, request.Body.Webhooks); err != nil {
		return nil, err
	}

	mcpServers, err := resolveMcpServers(ctx, client, request.Body.McpServers)
	if err != nil {
		return nil, err
	}

	create := client.Profile.Create().
		SetName(request.Body.Name).
		SetDescription(request.Body.Description).
		SetProvider(providerEntity).
		SetModel(modelRef.Model).
		SetNillableEffort(request.Body.Effort).
		SetSystemPrompt(request.Body.SystemPrompt).
		SetNillablePromptInjectionGuard(request.Body.PromptInjectionGuard).
		SetMaxSteps(request.Body.MaxSteps).
		AddMcpServerIDs(mcpServers...).
		AddWebhookIDs(request.Body.Webhooks...)
	if schema := request.Body.ExtraReviewSchema.ToOutputSchema(); schema != nil {
		create.SetExtraReviewSchema(schema)
	}
	newProfile, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}

	profileEntity, err := queryProfiles(client).Where(profile.ID(newProfile.ID)).Only(ctx)
	if err != nil {
		return nil, err
	}

	return &ProfileResponse{Body: appai.ToProfileDto(profileEntity)}, nil
}

func queryProfiles(client *ent.Client) *ent.ProfileQuery {
	return client.Profile.
		Query().
		WithProvider().
		WithMcpServers().
		WithWebhooks()
}

func (h *ProfileHandler) ListProfiles(ctx context.Context, request *PageRequest) (*PageResponse[*appai.ProfileDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := queryProfiles(client)
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	profiles, err := query.
		Order(profile.ByID()).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	profileDtos := make([]*appai.ProfileDto, len(profiles))
	for i, profileEntity := range profiles {
		profileDtos[i] = appai.ToProfileDto(profileEntity)
	}
	return &PageResponse[*appai.ProfileDto]{
		Body: PageBody[*appai.ProfileDto]{
			TotalCount: totalCount,
			Items:      profileDtos,
		},
	}, nil
}

type GetProfileByIdRequest struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the profile (UUIDv7)"`
}

func (h *ProfileHandler) GetProfileById(ctx context.Context, request *GetProfileByIdRequest) (*ProfileResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	profileEntity, err := queryProfiles(client).Where(profile.ID(request.Id)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Profile not found")
	}
	if err != nil {
		return nil, err
	}

	return &ProfileResponse{Body: appai.ToProfileDto(profileEntity)}, nil
}

type UpdateProfileRequest struct {
	Id   uuid.UUID `path:"id" doc:"Unique identifier of the profile (UUIDv7)"`
	Body struct {
		Description *string         `json:"description,omitempty" maxLength:"500" doc:"Free-text description of the profile"`
		Status      *profile.Status `json:"status,omitempty" enum:"active,inactive" doc:"Inactive profiles can't be used for new reports"`
	}
}

func (h *ProfileHandler) UpdateProfile(ctx context.Context, request *UpdateProfileRequest) (*ProfileResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	err = client.Profile.UpdateOneID(request.Id).
		SetNillableDescription(request.Body.Description).
		SetNillableStatus(request.Body.Status).
		Exec(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Profile not found")
	}
	if err != nil {
		return nil, err
	}

	profileEntity, err := queryProfiles(client).Where(profile.ID(request.Id)).Only(ctx)
	if err != nil {
		return nil, err
	}

	return &ProfileResponse{Body: appai.ToProfileDto(profileEntity)}, nil
}
