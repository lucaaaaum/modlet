package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"modlet/cmd/api/workers"
	"modlet/ent"
	"modlet/ent/profile"
	"modlet/ent/provider"
	"modlet/ent/report"
	"modlet/internal/application/moderation"
	"modlet/internal/application/uow"
	"modlet/internal/domain/ai"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

type ReportHandler struct {
	uow         *uow.Manager
	riverClient *river.Client[pgx.Tx]
}

func NewReportHandler(uow *uow.Manager, riverClient *river.Client[pgx.Tx]) *ReportHandler {
	return &ReportHandler{
		uow:         uow,
		riverClient: riverClient,
	}
}

func (h *ReportHandler) MapEndpoints(api huma.API) {
	reports := huma.NewGroup(api, "/reports")
	reports.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Reports")
	})
	read, write := newReadWriteRouters(reports, h.uow)
	post(write, "", h.RegisterReport, func(o *huma.Operation) {
		o.Summary = "Register a new report"
		o.Description = "Registers a new report and queues it for moderation."
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "/{id}", h.GetReportById, func(o *huma.Operation) {
		o.Summary = "Get a report by ID"
		o.Description = "Retrieves a report by its unique identifier."
	})
}

type RegisterReportRequest struct {
	Body RegisterReportBody
}

type RegisterReportBody struct {
	Profile    string          `json:"profile,omitempty" maxLength:"100" doc:"Name of the profile to moderate the report with. Mutually exclusive with model, effort and mcp_servers"`
	Model      string          `json:"model,omitempty" minLength:"3" maxLength:"251" doc:"Model that moderates the report, as \"provider/model\" (e.g. openai/gpt-5 or openrouter/anthropic/claude-sonnet-5-5), where provider is the name of a registered provider. Required unless profile is given"`
	Effort     *ai.Effort      `json:"effort,omitempty" enum:"none,minimal,low,medium,high,xhigh,max" doc:"How much the model reasons before answering; providers that lack a level get the closest one. Omit for the provider's default"`
	MCPServers []uuid.UUID     `json:"mcp_servers,omitempty" doc:"MCP servers the agent may consult while moderating"`
	Payload    json.RawMessage `json:"payload" doc:"Reported content, in any JSON shape the client platform uses"`
}

type ReportResponse struct {
	Body *moderation.ReportDto
}

func (h *ReportHandler) RegisterReport(ctx context.Context, request *RegisterReportRequest) (*ReportResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	create := client.Report.Create().SetPayload(request.Body.Payload)
	if err := applySetup(ctx, client, create, request.Body); err != nil {
		return nil, err
	}

	newReport, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}

	// The River client runs on its own pgx pool, outside this transaction, so
	// the job is only enqueued once the report is committed and visible to the
	// worker.
	err = uow.OnCommit(ctx, func(ctx context.Context) error {
		_, err := h.riverClient.Insert(ctx, workers.ModerationArgs{
			ReportId: newReport.ID,
		}, nil)
		return err
	})
	if err != nil {
		return nil, err
	}

	reportEntity, err := queryReport(client, newReport.ID).Only(ctx)
	if err != nil {
		return nil, err
	}

	return &ReportResponse{Body: moderation.FromEntity(reportEntity)}, nil
}

// applySetup copies a profile's setup onto the report instead of leaving the
// worker to read it from the profile, so every report carries the model it is
// moderated with whether it came from a profile or not.
func applySetup(ctx context.Context, client *ent.Client, create *ent.ReportCreate, body RegisterReportBody) error {
	switch {
	case body.Profile != "" && (body.Model != "" || body.Effort != nil || len(body.MCPServers) > 0):
		return huma.Error422UnprocessableEntity("profile can't be combined with model, effort or mcp_servers")
	case body.Profile != "":
		return applyProfile(ctx, client, create, body.Profile)
	case body.Model != "":
		return applyModel(ctx, client, create, body)
	default:
		return huma.Error422UnprocessableEntity("either profile or model is required")
	}
}

func applyProfile(ctx context.Context, client *ent.Client, create *ent.ReportCreate, name string) error {
	profileEntity, err := client.Profile.Query().
		Where(profile.Name(name)).
		WithProvider().
		WithMcpServers().
		Only(ctx)
	if ent.IsNotFound(err) {
		return huma.Error422UnprocessableEntity(fmt.Sprintf("profile %q does not exist", name))
	}
	if err != nil {
		return err
	}
	if profileEntity.Status != profile.StatusActive {
		return huma.Error422UnprocessableEntity(fmt.Sprintf("profile %q is inactive", name))
	}
	providerEntity := profileEntity.Edges.Provider
	if providerEntity.Status != provider.StatusActive {
		return huma.Error422UnprocessableEntity(fmt.Sprintf("provider %q is inactive", providerEntity.Name))
	}

	create.
		SetProfile(profileEntity).
		SetProvider(providerEntity).
		SetModel(profileEntity.Model).
		SetNillableEffort(profileEntity.Effort).
		AddMcpServers(profileEntity.Edges.McpServers...)
	return nil
}

func applyModel(ctx context.Context, client *ent.Client, create *ent.ReportCreate, body RegisterReportBody) error {
	modelRef, err := ai.ParseModelRef(body.Model)
	if err != nil {
		return huma.Error422UnprocessableEntity(err.Error())
	}

	providerEntity, err := activeProvider(ctx, client, modelRef.Provider)
	if err != nil {
		return err
	}

	create.
		SetProvider(providerEntity).
		SetModel(modelRef.Model).
		SetNillableEffort(body.Effort).
		AddMcpServerIDs(body.MCPServers...)
	return nil
}

func activeProvider(ctx context.Context, client *ent.Client, name string) (*ent.Provider, error) {
	providerEntity, err := client.Provider.Query().Where(provider.Name(name)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("provider %q does not exist", name))
	}
	if err != nil {
		return nil, err
	}
	if providerEntity.Status != provider.StatusActive {
		return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("provider %q is inactive", name))
	}
	return providerEntity, nil
}

func queryReport(client *ent.Client, id uuid.UUID) *ent.ReportQuery {
	return client.Report.
		Query().
		Where(report.ID(id)).
		WithCategory().
		WithProvider().
		WithProfile()
}

type GetReportByIdRequest struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the report (UUIDv7)"`
}

func (h *ReportHandler) GetReportById(ctx context.Context, request *GetReportByIdRequest) (*ReportResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	reportEntity, err := queryReport(client, request.Id).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Report not found")
	}
	if err != nil {
		return nil, err
	}

	return &ReportResponse{Body: moderation.FromEntity(reportEntity)}, nil
}
