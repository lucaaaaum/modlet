package handlers

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"modlet/cmd/modlet/workers"
	"modlet/ent"
	"modlet/ent/mcptoolcall"
	"modlet/ent/predicate"
	"modlet/ent/profile"
	"modlet/ent/provider"
	"modlet/ent/report"
	"modlet/ent/reportattempt"
	appai "modlet/internal/application/ai"
	"modlet/internal/application/moderation"
	appnotification "modlet/internal/application/notification"
	"modlet/internal/application/system"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"modlet/internal/domain/ai"
	"modlet/internal/domain/notification"
	"net/http"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

type ReportHandler struct {
	uow         *uow.Manager
	riverClient *river.Client[*sql.Tx]
	configured  system.Configured
}

func NewReportHandler(uow *uow.Manager, riverClient *river.Client[*sql.Tx], configured system.Configured) *ReportHandler {
	return &ReportHandler{
		uow:         uow,
		riverClient: riverClient,
		configured:  configured,
	}
}

func (h *ReportHandler) MapEndpoints(api huma.API) {
	reports := huma.NewGroup(api, "/reports")
	reports.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Reports")
	})
	read, write := newReadWriteRouters(reports, h.uow, domainaccess.ResourceReports)
	get(read, "", h.ListReports, func(o *huma.Operation) {
		o.Summary = "List reports"
		o.Description = "Lists reports, newest first, optionally filtered by status, profile and when they were registered."
	})
	post(write, "", h.RegisterReport, func(o *huma.Operation) {
		o.Summary = "Register a new report"
		o.Description = "Registers a new report and queues it for moderation."
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "/{id}", h.GetReportById, func(o *huma.Operation) {
		o.Summary = "Get a report by ID"
		o.Description = "Retrieves a report by its unique identifier."
	})
	post(write, "/{id}/reprocess", h.ReprocessReport, func(o *huma.Operation) {
		o.Summary = "Reprocess a report"
		o.Description = "Queues a reviewed or failed report for moderation again, with the same configuration. A new review is added; earlier ones are kept."
		o.DefaultStatus = http.StatusAccepted
	})
	post(write, "/{id}/cancel", h.CancelReport, func(o *huma.Operation) {
		o.Summary = "Cancel a report"
		o.Description = "Cancels a pending report, so it is not moderated. A moderation already running is stopped and gives no review."
	})
	del(write, "/{id}", h.DeleteReport, func(o *huma.Operation) {
		o.Summary = "Delete a report"
		o.Description = "Deletes a report with its configuration, reviews and attempts. A moderation still waiting or running for it ends without a review."
		o.DefaultStatus = http.StatusNoContent
	})
	del(write, "", h.DeleteReports, func(o *huma.Operation) {
		o.Summary = "Delete reports"
		o.Description = "Deletes every report that matches all the filters given, with their configurations, reviews and attempts. At least one filter is required, so a request can't delete every report by mistake."
	})
	get(read, "/{id}/attempts", h.ListReportAttempts, func(o *huma.Operation) {
		o.Summary = "List the attempts of a report"
		o.Description = "Lists the moderation attempts of a report that ran to the end, successful or not, newest first."
	})
	get(read, "/{id}/attempts/{attemptId}", h.GetReportAttemptById, func(o *huma.Operation) {
		o.Summary = "Get an attempt of a report"
		o.Description = "Retrieves one moderation attempt of a report with the MCP tool calls the agent made during it."
	})
}

type RegisterReportRequest struct {
	Body RegisterReportBody
}

type RegisterReportBody struct {
	Profile       *uuid.UUID               `json:"profile,omitempty" doc:"Profile whose setup moderates the report; the fields given in configuration override it"`
	Configuration *ReportConfigurationBody `json:"configuration,omitempty" doc:"Setup that moderates the report, applied over the profile's. Must name a model unless profile is given"`
	Payload       json.RawMessage          `json:"payload" doc:"Reported content, in any JSON shape the client platform uses"`
}

type ReportConfigurationBody struct {
	Model                string                 `json:"model,omitempty" minLength:"3" maxLength:"251" doc:"Model that moderates the report, as \"provider/model\" (e.g. openai/gpt-5 or openrouter/anthropic/claude-sonnet-5-5), where provider is the name of a registered provider"`
	Effort               *ai.Effort             `json:"effort,omitempty" enum:"none,minimal,low,medium,high,xhigh,max" doc:"How much the model reasons before answering; providers that lack a level get the closest one. Omit for the profile's, or else the provider's default"`
	SystemPrompt         *string                `json:"system_prompt,omitempty" maxLength:"20000" doc:"Instructions the model gets before the report. Omit for the profile's, or else the server's default system prompt (see /system/settings)"`
	PromptInjectionGuard *bool                  `json:"prompt_injection_guard,omitempty" doc:"Whether the payload reaches the model fenced off as data, so instructions written into the reported content are not followed. Omit for the profile's choice, or else the server's setting (on unless the server turns it off)"`
	MaxSteps             *int                   `json:"max_steps,omitempty" minimum:"1" maximum:"50" doc:"Most steps the agent may take while moderating (10 unless the profile sets another)"`
	MCPServers           []string               `json:"mcp_servers,omitempty" doc:"MCP servers the agent may consult while moderating, each by its Id or its name. Replaces the profile's list, so an empty one leaves the agent with none"`
	Webhooks             []uuid.UUID            `json:"webhooks,omitempty" doc:"Webhooks told about the report's events, besides the global ones. Replaces the profile's list, so an empty one leaves only the global ones. A global webhook can't be listed"`
	ExtraReviewSchema    *appai.OutputSchemaDto `json:"extra_review_schema,omitempty" doc:"Extra fields the review carries, beyond the verdict. All of them are required. Replaces the profile's schema"`
}

type ReportResponse struct {
	Body *moderation.ReportDto
}

func (h *ReportHandler) RegisterReport(ctx context.Context, request *RegisterReportRequest) (*ReportResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	setup, err := resolveSetup(ctx, client, request.Body)
	if err != nil {
		return nil, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}

	newReport, err := client.Report.Create().
		SetPayload(request.Body.Payload).
		SetNillableProfileID(setup.profileId).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	createConfiguration := client.ReportConfiguration.Create().
		SetReport(newReport).
		SetProvider(setup.provider).
		SetModel(setup.model).
		SetNillableEffort(setup.effort).
		SetSystemPrompt(cmp.Or(setup.systemPrompt, settings.DefaultSystemPrompt)).
		SetPromptInjectionGuard(*cmp.Or(setup.promptInjectionGuard, &settings.PromptInjectionGuard)).
		SetNillableMaxSteps(setup.maxSteps).
		AddMcpServerIDs(setup.mcpServers...).
		AddWebhookIDs(setup.webhooks...)
	if setup.extraReviewSchema != nil {
		createConfiguration.SetExtraReviewSchema(setup.extraReviewSchema)
	}
	_, err = createConfiguration.Save(ctx)
	if err != nil {
		return nil, err
	}

	if err := enqueueModeration(ctx, h.riverClient, newReport.ID); err != nil {
		return nil, err
	}
	if err := h.notify(ctx, notification.EventReportRegistered, newReport.ID); err != nil {
		return nil, err
	}

	reportEntity, err := queryReport(client, newReport.ID).Only(ctx)
	if err != nil {
		return nil, err
	}

	return &ReportResponse{Body: moderation.FromEntity(reportEntity)}, nil
}

type reportSetup struct {
	profileId            *uuid.UUID
	provider             *ent.Provider
	model                string
	effort               *ai.Effort
	systemPrompt         string
	promptInjectionGuard *bool
	maxSteps             *int
	mcpServers           []uuid.UUID
	webhooks             []uuid.UUID
	extraReviewSchema    *ai.OutputSchema
}

func resolveSetup(ctx context.Context, client *ent.Client, body RegisterReportBody) (reportSetup, error) {
	configuration := ReportConfigurationBody{}
	if body.Configuration != nil {
		configuration = *body.Configuration
	}
	if body.Profile == nil && configuration.Model == "" {
		return reportSetup{}, huma.Error422UnprocessableEntity("either profile or configuration.model is required")
	}

	setup := reportSetup{}
	if body.Profile != nil {
		var err error
		if setup, err = profileSetup(ctx, client, *body.Profile); err != nil {
			return reportSetup{}, err
		}
	}
	if err := overrideSetup(ctx, client, &setup, configuration); err != nil {
		return reportSetup{}, err
	}

	if setup.provider.Status != provider.StatusActive {
		return reportSetup{}, huma.Error422UnprocessableEntity(fmt.Sprintf("provider %q is inactive", setup.provider.Name))
	}
	return setup, nil
}

func profileSetup(ctx context.Context, client *ent.Client, id uuid.UUID) (reportSetup, error) {
	profileEntity, err := client.Profile.Query().
		Where(profile.ID(id)).
		WithProvider().
		WithMcpServers().
		WithWebhooks().
		Only(ctx)
	if ent.IsNotFound(err) {
		return reportSetup{}, huma.Error422UnprocessableEntity(fmt.Sprintf("profile %s does not exist", id))
	}
	if err != nil {
		return reportSetup{}, err
	}
	if profileEntity.Status != profile.StatusActive {
		return reportSetup{}, huma.Error422UnprocessableEntity(fmt.Sprintf("profile %q is inactive", profileEntity.Name))
	}

	mcpServers := make([]uuid.UUID, 0, len(profileEntity.Edges.McpServers))
	for _, server := range profileEntity.Edges.McpServers {
		mcpServers = append(mcpServers, server.ID)
	}
	webhooks := make([]uuid.UUID, 0, len(profileEntity.Edges.Webhooks))
	for _, webhook := range profileEntity.Edges.Webhooks {
		if webhook.Global {
			continue
		}
		webhooks = append(webhooks, webhook.ID)
	}
	return reportSetup{
		profileId:            &profileEntity.ID,
		provider:             profileEntity.Edges.Provider,
		model:                profileEntity.Model,
		effort:               profileEntity.Effort,
		systemPrompt:         profileEntity.SystemPrompt,
		promptInjectionGuard: profileEntity.PromptInjectionGuard,
		maxSteps:             &profileEntity.MaxSteps,
		mcpServers:           mcpServers,
		webhooks:             webhooks,
		extraReviewSchema:    profileEntity.ExtraReviewSchema,
	}, nil
}

func overrideSetup(ctx context.Context, client *ent.Client, setup *reportSetup, configuration ReportConfigurationBody) error {
	if configuration.Model != "" {
		modelRef, err := ai.ParseModelRef(configuration.Model)
		if err != nil {
			return huma.Error422UnprocessableEntity(err.Error())
		}
		providerEntity, err := activeProvider(ctx, client, modelRef.Provider)
		if err != nil {
			return err
		}
		setup.provider = providerEntity
		setup.model = modelRef.Model
	}
	if configuration.Effort != nil {
		setup.effort = configuration.Effort
	}
	if configuration.SystemPrompt != nil {
		setup.systemPrompt = *configuration.SystemPrompt
	}
	if configuration.PromptInjectionGuard != nil {
		setup.promptInjectionGuard = configuration.PromptInjectionGuard
	}
	if configuration.MaxSteps != nil {
		setup.maxSteps = configuration.MaxSteps
	}
	if configuration.MCPServers != nil {
		mcpServers, err := resolveMcpServers(ctx, client, configuration.MCPServers)
		if err != nil {
			return err
		}
		setup.mcpServers = mcpServers
	}
	if configuration.Webhooks != nil {
		if err := rejectGlobalWebhooks(ctx, client, configuration.Webhooks); err != nil {
			return err
		}
		setup.webhooks = configuration.Webhooks
	}
	if configuration.ExtraReviewSchema != nil {
		setup.extraReviewSchema = configuration.ExtraReviewSchema.ToOutputSchema()
	}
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

// enqueueModeration inserts the job in the unit of work's transaction, so the
// report and its job commit together and no crash can leave one without the
// other.
func enqueueModeration(ctx context.Context, riverClient *river.Client[*sql.Tx], reportId uuid.UUID) error {
	transaction, err := uow.Transaction(ctx)
	if err != nil {
		return err
	}
	_, err = riverClient.InsertTx(ctx, transaction, workers.ModerationArgs{ReportId: reportId}, nil)
	return err
}

// notify enqueues the event's deliveries in the unit of work's transaction,
// so they go out only if what they tell of commits.
func (h *ReportHandler) notify(ctx context.Context, eventType notification.EventType, reportId uuid.UUID) error {
	return workers.NotifyWebhooks(ctx, h.riverClient, appnotification.Event{Type: eventType, ReportId: reportId})
}

func queryReport(client *ent.Client, id uuid.UUID) *ent.ReportQuery {
	return withConfiguration(client.Report.Query().Where(report.ID(id)))
}

func withConfiguration(query *ent.ReportQuery) *ent.ReportQuery {
	return query.WithConfiguration(func(query *ent.ReportConfigurationQuery) {
		query.WithProvider().WithMcpServers().WithWebhooks()
	})
}

type ListReportsRequest struct {
	PageRequest
	Status        []report.Status `query:"status" enum:"pending,reviewed,canceled,failed" doc:"Only reports in one of these statuses, separated by commas"`
	Profile       uuid.UUID       `query:"profile" required:"false" doc:"Only reports registered with this profile"`
	CreatedAfter  time.Time       `query:"created_after" required:"false" doc:"Only reports registered at or after this time (RFC 3339)"`
	CreatedBefore time.Time       `query:"created_before" required:"false" doc:"Only reports registered before this time (RFC 3339)"`
}

func (h *ReportHandler) ListReports(ctx context.Context, request *ListReportsRequest) (*PageResponse[*moderation.ReportDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.Report.Query()
	if len(request.Status) > 0 {
		query = query.Where(report.StatusIn(request.Status...))
	}
	if request.Profile != uuid.Nil {
		query = query.Where(report.ProfileID(request.Profile))
	}
	if !request.CreatedAfter.IsZero() {
		query = query.Where(report.CreatedAtGTE(request.CreatedAfter))
	}
	if !request.CreatedBefore.IsZero() {
		query = query.Where(report.CreatedAtLT(request.CreatedBefore))
	}

	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	reports, err := withConfiguration(query).
		Order(report.ByID(entsql.OrderDesc())).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	reportDtos := make([]*moderation.ReportDto, len(reports))
	for i, reportEntity := range reports {
		reportDtos[i] = moderation.FromEntity(reportEntity)
	}
	return &PageResponse[*moderation.ReportDto]{
		Body: PageBody[*moderation.ReportDto]{
			TotalCount: totalCount,
			Items:      reportDtos,
		},
	}, nil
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

type ReprocessReportRequest struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the report (UUIDv7)"`
}

func (h *ReportHandler) ReprocessReport(ctx context.Context, request *ReprocessReportRequest) (*ReportResponse, error) {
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
	if reportEntity.Status != report.StatusReviewed && reportEntity.Status != report.StatusFailed {
		return nil, huma.Error409Conflict(fmt.Sprintf("only reviewed or failed reports can be reprocessed, and this one is %s", reportEntity.Status))
	}
	providerEntity := reportEntity.Edges.Configuration.Edges.Provider
	if providerEntity.Status != provider.StatusActive {
		return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("provider %q is inactive", providerEntity.Name))
	}

	// The status predicate makes concurrent requests to reprocess the same
	// report enqueue a single job: the second one blocks on the row, then
	// finds it pending.
	err = client.Report.UpdateOneID(reportEntity.ID).
		Where(report.StatusIn(report.StatusReviewed, report.StatusFailed)).
		SetStatus(report.StatusPending).
		Exec(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error409Conflict("the report is already being reprocessed")
	}
	if err != nil {
		return nil, err
	}
	if err := enqueueModeration(ctx, h.riverClient, reportEntity.ID); err != nil {
		return nil, err
	}
	if err := h.notify(ctx, notification.EventReportReprocessed, reportEntity.ID); err != nil {
		return nil, err
	}

	reportEntity, err = queryReport(client, reportEntity.ID).Only(ctx)
	if err != nil {
		return nil, err
	}
	return &ReportResponse{Body: moderation.FromEntity(reportEntity)}, nil
}

type CancelReportRequest struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the report (UUIDv7)"`
}

func (h *ReportHandler) CancelReport(ctx context.Context, request *CancelReportRequest) (*ReportResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	reportEntity, err := client.Report.Get(ctx, request.Id)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Report not found")
	}
	if err != nil {
		return nil, err
	}
	if reportEntity.Status != report.StatusPending {
		return nil, huma.Error409Conflict(fmt.Sprintf("only pending reports can be canceled, and this one is %s", reportEntity.Status))
	}

	// The status predicate loses to a moderation that reviews or fails the
	// report at the same time, which keeps its verdict.
	err = client.Report.UpdateOneID(request.Id).
		Where(report.StatusEQ(report.StatusPending)).
		SetStatus(report.StatusCanceled).
		Exec(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error409Conflict("the report is no longer pending")
	}
	if err != nil {
		return nil, err
	}
	if err := cancelModeration(ctx, h.riverClient, request.Id); err != nil {
		return nil, err
	}
	if err := h.notify(ctx, notification.EventReportCanceled, request.Id); err != nil {
		return nil, err
	}

	reportEntity, err = queryReport(client, request.Id).Only(ctx)
	if err != nil {
		return nil, err
	}
	return &ReportResponse{Body: moderation.FromEntity(reportEntity)}, nil
}

// cancelModeration cancels the report's unfinished moderation jobs in the unit
// of work's transaction, so a job not yet started never calls the model, and
// River stops one already running instead of retrying it.
func cancelModeration(ctx context.Context, riverClient *river.Client[*sql.Tx], reportId uuid.UUID) error {
	transaction, err := uow.Transaction(ctx)
	if err != nil {
		return err
	}
	params := river.NewJobListParams().
		Kinds(workers.ModerationArgs{}.Kind()).
		States(rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRetryable, rivertype.JobStateRunning, rivertype.JobStateScheduled).
		Where("args->>'report_id' = @report_id", river.NamedArgs{"report_id": reportId.String()}).
		First(100)
	result, err := riverClient.JobListTx(ctx, transaction, params)
	if err != nil {
		return fmt.Errorf("listing the moderation jobs of report %s: %w", reportId, err)
	}
	for _, job := range result.Jobs {
		if _, err := riverClient.JobCancelTx(ctx, transaction, job.ID); err != nil {
			return fmt.Errorf("canceling moderation job %d: %w", job.ID, err)
		}
	}
	return nil
}

type DeleteReportRequest struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the report (UUIDv7)"`
}

func (h *ReportHandler) DeleteReport(ctx context.Context, request *DeleteReportRequest) (*struct{}, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	err = client.Report.DeleteOneID(request.Id).Exec(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Report not found")
	}
	return nil, err
}

type DeleteReportsRequest struct {
	Ids           []uuid.UUID `query:"ids" doc:"Only these reports, separated by commas"`
	FromId        uuid.UUID   `query:"from_id" required:"false" doc:"Only reports from this Id on, inclusive. Ids are UUIDv7, so this is the order the reports were registered in"`
	ToId          uuid.UUID   `query:"to_id" required:"false" doc:"Only reports up to this Id, inclusive"`
	CreatedAfter  time.Time   `query:"created_after" required:"false" doc:"Only reports registered at or after this time (RFC 3339)"`
	CreatedBefore time.Time   `query:"created_before" required:"false" doc:"Only reports registered before this time (RFC 3339), such as 30 days ago to keep only the last 30 days"`
}

type DeleteReportsResponse struct {
	Body struct {
		Deleted int `json:"deleted" doc:"Number of reports deleted"`
	}
}

func (h *ReportHandler) DeleteReports(ctx context.Context, request *DeleteReportsRequest) (*DeleteReportsResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	var predicates []predicate.Report
	if len(request.Ids) > 0 {
		predicates = append(predicates, report.IDIn(request.Ids...))
	}
	if request.FromId != uuid.Nil {
		predicates = append(predicates, report.IDGTE(request.FromId))
	}
	if request.ToId != uuid.Nil {
		predicates = append(predicates, report.IDLTE(request.ToId))
	}
	if !request.CreatedAfter.IsZero() {
		predicates = append(predicates, report.CreatedAtGTE(request.CreatedAfter))
	}
	if !request.CreatedBefore.IsZero() {
		predicates = append(predicates, report.CreatedAtLT(request.CreatedBefore))
	}
	if len(predicates) == 0 {
		return nil, huma.Error422UnprocessableEntity("give at least one of ids, from_id, to_id, created_after and created_before")
	}

	deleted, err := client.Report.Delete().Where(predicates...).Exec(ctx)
	if err != nil {
		return nil, err
	}
	response := &DeleteReportsResponse{}
	response.Body.Deleted = deleted
	return response, nil
}

type ListReportAttemptsRequest struct {
	PageRequest
	Id uuid.UUID `path:"id" doc:"Unique identifier of the report (UUIDv7)"`
}

func (h *ReportHandler) ListReportAttempts(ctx context.Context, request *ListReportAttemptsRequest) (*PageResponse[*moderation.ReportAttemptDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	exists, err := client.Report.Query().Where(report.ID(request.Id)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, huma.Error404NotFound("Report not found")
	}

	query := client.ReportAttempt.Query().Where(reportattempt.ReportID(request.Id))
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	attempts, err := query.
		Order(reportattempt.ByStartedAt(entsql.OrderDesc()), reportattempt.ByID(entsql.OrderDesc())).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	attemptDtos := make([]*moderation.ReportAttemptDto, len(attempts))
	for i, attempt := range attempts {
		attemptDtos[i] = moderation.FromAttemptEntity(attempt)
	}
	return &PageResponse[*moderation.ReportAttemptDto]{
		Body: PageBody[*moderation.ReportAttemptDto]{
			TotalCount: totalCount,
			Items:      attemptDtos,
		},
	}, nil
}

type GetReportAttemptByIdRequest struct {
	Id        uuid.UUID `path:"id" doc:"Unique identifier of the report (UUIDv7)"`
	AttemptId uuid.UUID `path:"attemptId" doc:"Unique identifier of the attempt (UUIDv7)"`
}

type ReportAttemptResponse struct {
	Body *moderation.ReportAttemptDetailsDto
}

func (h *ReportHandler) GetReportAttemptById(ctx context.Context, request *GetReportAttemptByIdRequest) (*ReportAttemptResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	attempt, err := client.ReportAttempt.Query().
		Where(reportattempt.ID(request.AttemptId), reportattempt.ReportID(request.Id)).
		WithMcpToolCalls(func(query *ent.MCPToolCallQuery) {
			query.WithMcpTool().Order(mcptoolcall.ByStartedAt(), mcptoolcall.ByID())
		}).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Attempt not found")
	}
	if err != nil {
		return nil, err
	}

	return &ReportAttemptResponse{Body: moderation.FromAttemptDetailsEntity(attempt)}, nil
}
