package workers

import (
	"context"
	"errors"
	"fmt"
	"modlet/ent"
	"modlet/ent/mcpserver"
	"modlet/ent/mcptool"
	"modlet/ent/mcptoolcall"
	"modlet/ent/provider"
	"modlet/ent/report"
	"modlet/ent/reportattempt"
	appnotification "modlet/internal/application/notification"
	"modlet/internal/application/uow"
	"modlet/internal/domain/moderation"
	"modlet/internal/domain/notification"
	"modlet/internal/infrastructure/encryption"
	"time"

	"charm.land/log/v2"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
)

type ModerationArgs struct {
	ReportId uuid.UUID `json:"report_id"`
}

func (ModerationArgs) Kind() string {
	return "moderation"
}

type ModerationWorker struct {
	uow       *uow.Manager
	moderator moderation.Moderator
	inserter  JobInserter
	cipher    *encryption.Cipher
	river.WorkerDefaults[ModerationArgs]
}

func NewModerationWorker(uow *uow.Manager, moderator moderation.Moderator, inserter JobInserter, cipher *encryption.Cipher) *ModerationWorker {
	return &ModerationWorker{
		uow:       uow,
		moderator: moderator,
		inserter:  inserter,
		cipher:    cipher,
	}
}

// attempt gathers what one run of the job learns along the way, because its
// record needs it whether the run succeeds or fails.
type attempt struct {
	reportId  uuid.UUID
	startedAt time.Time
	servers   []*ent.MCPServer
	trace     moderation.ModerationTrace
}

// Work keeps the moderation call outside any transaction, because it can take
// minutes and would otherwise hold a database connection open the whole time.
func (w *ModerationWorker) Work(ctx context.Context, job *river.Job[ModerationArgs]) error {
	log.Infof("starting job %v", job.ID)
	current := &attempt{reportId: job.Args.ReportId, startedAt: time.Now().UTC()}

	err := w.moderate(ctx, current)
	if errors.Is(err, errReportNotPending) {
		log.Infof("skipping job %v: report %s is no longer pending", job.ID, job.Args.ReportId)
		return nil
	}
	if errors.Is(err, errReportDeleted) {
		log.Infof("skipping job %v: report %s was deleted", job.ID, job.Args.ReportId)
		return nil
	}
	if err == nil {
		log.Infof("finished job %v", job.ID)
		return nil
	}

	w.recordFailedAttempt(ctx, current, err)
	if errors.Is(err, moderation.ErrPermanent) {
		log.Errorf("cancelling job %v: %v", job.ID, err)
		return river.JobCancel(err)
	}
	return err
}

// errReportNotPending marks a job whose report was already handled, which
// happens when River retries a job whose review was committed before the job
// itself could be marked as completed.
var errReportNotPending = errors.New("report is no longer pending")

// errReportDeleted marks a job whose report was deleted while it waited, which
// leaves nothing to moderate and nowhere to record an attempt.
var errReportDeleted = errors.New("report was deleted")

func (w *ModerationWorker) moderate(ctx context.Context, current *attempt) error {
	reportEntity, err := w.load(ctx, current.reportId)
	if err != nil {
		return err
	}
	current.servers = reportEntity.Edges.Configuration.Edges.McpServers

	request, err := w.moderationRequest(reportEntity)
	if err != nil {
		return err
	}
	response, trace, err := w.moderator.Moderate(ctx, request)
	current.trace = trace
	if err != nil {
		return fmt.Errorf("moderating report %s: %w", reportEntity.ID, err)
	}

	return w.persist(ctx, current, response)
}

func (w *ModerationWorker) load(ctx context.Context, reportId uuid.UUID) (*ent.Report, error) {
	var reportEntity *ent.Report
	err := w.uow.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		reportEntity, err = client.Report.Query().
			Where(report.ID(reportId)).
			WithConfiguration(func(query *ent.ReportConfigurationQuery) {
				query.WithProvider().WithMcpServers(func(query *ent.MCPServerQuery) {
					query.Where(mcpserver.StatusEQ(mcpserver.StatusActive))
				})
			}).
			Only(ctx)
		if ent.IsNotFound(err) {
			return errReportDeleted
		}
		if err != nil {
			return fmt.Errorf("loading report %s: %w", reportId, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if reportEntity.Status != report.StatusPending {
		return nil, errReportNotPending
	}
	configuration := reportEntity.Edges.Configuration
	if configuration == nil {
		return nil, fmt.Errorf("%w: report %s has no configuration", moderation.ErrPermanent, reportEntity.ID)
	}
	if configuration.Edges.Provider.Status != provider.StatusActive {
		return nil, fmt.Errorf("%w: provider %s is inactive", moderation.ErrPermanent, configuration.Edges.Provider.Name)
	}
	return reportEntity, nil
}

func (w *ModerationWorker) moderationRequest(reportEntity *ent.Report) (moderation.ModerationRequest, error) {
	configuration := reportEntity.Edges.Configuration
	providerEntity := configuration.Edges.Provider
	apiKey, err := w.apiKey(providerEntity)
	if err != nil {
		return moderation.ModerationRequest{}, err
	}
	mcpServers := make([]moderation.MCPServer, len(configuration.Edges.McpServers))
	for i, mcpServer := range configuration.Edges.McpServers {
		mcpServers[i] = moderation.MCPServer{Name: mcpServer.Name, URL: mcpServer.URL}
	}

	return moderation.ModerationRequest{
		Configuration: moderation.ModerationConfiguration{
			Provider: moderation.Provider{
				Kind:    providerEntity.Kind,
				BaseURL: providerEntity.BaseURL,
				APIKey:  apiKey,
			},
			Model:                configuration.Model,
			Effort:               configuration.Effort,
			SystemPrompt:         configuration.SystemPrompt,
			PromptInjectionGuard: configuration.PromptInjectionGuard,
			MaxSteps:             configuration.MaxSteps,
			MCPServers:           mcpServers,
			ExtraReviewSchema:    configuration.ExtraReviewSchema,
		},
		Payload: reportEntity.Payload,
	}, nil
}

// apiKey fails permanently when the key can't be opened, which means the
// encryption key changed since it was sealed: retrying won't help until the
// provider gets its key again.
func (w *ModerationWorker) apiKey(providerEntity *ent.Provider) (string, error) {
	if len(providerEntity.EncryptedAPIKey) == 0 {
		return "", nil
	}
	apiKey, err := w.cipher.Open(providerEntity.EncryptedAPIKey)
	if err != nil {
		return "", fmt.Errorf("%w: the API key of provider %s: %w", moderation.ErrPermanent, providerEntity.Name, err)
	}
	return apiKey, nil
}

func (w *ModerationWorker) persist(ctx context.Context, current *attempt, response *moderation.ModerationResponse) error {
	return w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}

		// The report is updated before the review is created so its row lock
		// serializes concurrent runs of the same job: the second one blocks,
		// then sees the report already reviewed and matches no row.
		_, err = client.Report.UpdateOneID(current.reportId).
			Where(report.StatusEQ(report.StatusPending)).
			SetStatus(report.StatusReviewed).
			SetReviewedAt(time.Now().UTC()).
			Save(ctx)
		if ent.IsNotFound(err) {
			return errReportNotPending
		}
		if err != nil {
			return fmt.Errorf("marking report %s as reviewed: %w", current.reportId, err)
		}

		attemptEntity, err := recordAttempt(ctx, client, current, nil)
		if err != nil {
			return err
		}

		create := client.Review.Create().
			SetReportID(current.reportId).
			SetAttemptID(attemptEntity.ID).
			SetStatus(response.Verdict)
		if response.Extra != nil {
			create.SetExtra(response.Extra)
		}
		review, err := create.Save(ctx)
		if err != nil {
			return fmt.Errorf("creating review for report %s: %w", current.reportId, err)
		}
		events, err := attemptEvents(ctx, client, attemptEntity)
		if err != nil {
			return err
		}
		events = append(events, appnotification.Event{Type: notification.EventReportReviewed, ReportId: current.reportId, Review: review})
		return NotifyWebhooks(ctx, w.inserter, events...)
	})
}

// recordAttempt records the attempt with its trace, as failed when failure is
// not nil.
func recordAttempt(ctx context.Context, client *ent.Client, current *attempt, failure error) (*ent.ReportAttempt, error) {
	create := client.ReportAttempt.Create().
		SetReportID(current.reportId).
		SetStatus(reportattempt.StatusSucceeded).
		SetStartedAt(current.startedAt).
		SetFinishedAt(time.Now().UTC()).
		SetInputTokens(current.trace.Usage.InputTokens).
		SetOutputTokens(current.trace.Usage.OutputTokens).
		SetReasoningTokens(current.trace.Usage.ReasoningTokens).
		SetCacheCreationTokens(current.trace.Usage.CacheCreationTokens).
		SetCacheReadTokens(current.trace.Usage.CacheReadTokens)
	if failure != nil {
		create.SetStatus(reportattempt.StatusFailed).SetError(failure.Error())
	}
	attemptEntity, err := create.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("recording the attempt of report %s: %w", current.reportId, err)
	}

	toolIds, err := syncTools(ctx, client, current)
	if err != nil {
		return nil, err
	}
	if err := recordCalls(ctx, client, current, attemptEntity.ID, toolIds); err != nil {
		return nil, err
	}
	return attemptEntity, nil
}

// toolKey names a tool the way the trace does, by its server's name.
type toolKey struct {
	server string
	tool   string
}

// syncTools makes each server's tools match what it listed: listed tools are
// created or refreshed as available, and the ones it no longer lists become
// unavailable rather than deleted, since recorded calls still point to them.
func syncTools(ctx context.Context, client *ent.Client, current *attempt) (map[toolKey]uuid.UUID, error) {
	serverIds := make(map[string]uuid.UUID, len(current.servers))
	for _, server := range current.servers {
		serverIds[server.Name] = server.ID
	}

	toolIds := make(map[toolKey]uuid.UUID)
	for _, listing := range current.trace.Listings {
		serverId, found := serverIds[listing.Server]
		if !found {
			return nil, fmt.Errorf("listing of unknown MCP server %q", listing.Server)
		}
		names := make([]string, len(listing.Tools))
		for i, tool := range listing.Tools {
			names[i] = tool.Name
			create := client.MCPTool.Create().
				SetMcpServerID(serverId).
				SetName(tool.Name).
				SetDescription(tool.Description).
				SetStatus(mcptool.StatusAvailable)
			if tool.InputSchema != nil {
				create.SetInputSchema(tool.InputSchema)
			}
			toolId, err := create.
				OnConflictColumns(mcptool.FieldName, mcptool.FieldMcpServerID).
				UpdateDescription().
				UpdateInputSchema().
				UpdateStatus().
				UpdateUpdatedAt().
				ID(ctx)
			if err != nil {
				return nil, fmt.Errorf("syncing tool %q of MCP server %q: %w", tool.Name, listing.Server, err)
			}
			toolIds[toolKey{listing.Server, tool.Name}] = toolId
		}
		err := client.MCPTool.Update().
			Where(mcptool.McpServerID(serverId), mcptool.NameNotIn(names...), mcptool.StatusEQ(mcptool.StatusAvailable)).
			SetStatus(mcptool.StatusUnavailable).
			Exec(ctx)
		if err != nil {
			return nil, fmt.Errorf("retiring the unlisted tools of MCP server %q: %w", listing.Server, err)
		}
	}
	return toolIds, nil
}

func recordCalls(ctx context.Context, client *ent.Client, current *attempt, attemptId uuid.UUID, toolIds map[toolKey]uuid.UUID) error {
	creates := make([]*ent.MCPToolCallCreate, 0, len(current.trace.Calls))
	for _, call := range current.trace.Calls {
		toolId, found := toolIds[toolKey{call.Server, call.Tool}]
		if !found {
			return fmt.Errorf("call to tool %q, which MCP server %q did not list", call.Tool, call.Server)
		}
		status := mcptoolcall.StatusSucceeded
		if call.Failed {
			status = mcptoolcall.StatusFailed
		}
		create := client.MCPToolCall.Create().
			SetAttemptID(attemptId).
			SetMcpToolID(toolId).
			SetStatus(status).
			SetResult(call.Result).
			SetStartedAt(call.StartedAt).
			SetFinishedAt(call.FinishedAt)
		if call.Arguments != nil {
			create.SetArguments(call.Arguments)
		}
		creates = append(creates, create)
	}
	if len(creates) == 0 {
		return nil
	}
	if err := client.MCPToolCall.CreateBulk(creates...).Exec(ctx); err != nil {
		return fmt.Errorf("recording the MCP tool calls of report %s: %w", current.reportId, err)
	}
	return nil
}

// attemptEvents tells of the attempt's tool calls, in the order they started,
// then of the attempt: they are recorded together when it ends, which is the
// first moment the worker can enqueue anything.
func attemptEvents(ctx context.Context, client *ent.Client, attemptEntity *ent.ReportAttempt) ([]appnotification.Event, error) {
	calls, err := client.MCPToolCall.Query().
		Where(mcptoolcall.AttemptID(attemptEntity.ID)).
		WithMcpTool().
		Order(mcptoolcall.ByStartedAt(), mcptoolcall.ByID()).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("loading the MCP tool calls of attempt %s: %w", attemptEntity.ID, err)
	}
	events := make([]appnotification.Event, 0, len(calls)+1)
	for _, call := range calls {
		events = append(events, appnotification.Event{Type: notification.EventToolCallFinished, ReportId: attemptEntity.ReportID, Attempt: attemptEntity, ToolCall: call})
	}
	return append(events, appnotification.Event{Type: notification.EventAttemptFinished, ReportId: attemptEntity.ReportID, Attempt: attemptEntity}), nil
}

// failedAttemptRecordTimeout bounds recording a failed attempt on a context of
// its own, since the failure is often the job's own context timing out.
const failedAttemptRecordTimeout = 10 * time.Second

// recordFailedAttempt only logs when it cannot record, so River still gets the
// moderation's error to decide whether to retry.
func (w *ModerationWorker) recordFailedAttempt(ctx context.Context, current *attempt, failure error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), failedAttemptRecordTimeout)
	defer cancel()

	err := w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		attemptEntity, err := recordAttempt(ctx, client, current, failure)
		if err != nil {
			return err
		}
		events, err := attemptEvents(ctx, client, attemptEntity)
		if err != nil {
			return err
		}
		return NotifyWebhooks(ctx, w.inserter, events...)
	})
	if err != nil {
		log.Errorf("recording the failed attempt of report %s: %v", current.reportId, err)
	}
}
