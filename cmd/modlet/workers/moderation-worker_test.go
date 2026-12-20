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
	_ "modlet/ent/runtime"
	"modlet/internal/application/uow"
	"modlet/internal/domain/ai"
	"modlet/internal/domain/moderation"
	"modlet/internal/infrastructure/database"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// postgresPort is the port of the throwaway server TestMain starts, or zero
// when PostgreSQL's binaries are not on PATH.
var postgresPort int

// TestMain runs one throwaway PostgreSQL server for the package, from the
// binaries the dev shell provides, so the tests need no server of their own.
func TestMain(m *testing.M) {
	stop, err := startPostgres()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	stop()
	os.Exit(code)
}

func startPostgres() (func(), error) {
	if _, err := exec.LookPath("initdb"); err != nil {
		return func() {}, nil
	}
	dir, err := os.MkdirTemp("", "modlet-postgres-")
	if err != nil {
		return nil, err
	}
	stop := func() {
		exec.Command("pg_ctl", "-D", dir, "-m", "immediate", "stop").Run()
		os.RemoveAll(dir)
	}
	if output, err := exec.Command("initdb", "-D", dir, "-U", "postgres", "--auth=trust").CombinedOutput(); err != nil {
		stop()
		return nil, fmt.Errorf("initdb: %w: %s", err, output)
	}
	port, err := freePort()
	if err != nil {
		stop()
		return nil, err
	}
	// No Unix socket: a temporary directory's path can be longer than a socket
	// path may be.
	options := fmt.Sprintf("-p %d -c listen_addresses=localhost -c unix_socket_directories=''", port)
	if output, err := exec.Command("pg_ctl", "-D", dir, "-o", options, "-l", filepath.Join(dir, "log"), "-w", "start").CombinedOutput(); err != nil {
		stop()
		return nil, fmt.Errorf("pg_ctl: %w: %s", err, output)
	}
	postgresPort = port
	return stop, nil
}

func freePort() (int, error) {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

func TestModerationWorkerReviewsAPendingReport(t *testing.T) {
	client, manager := newTestDatabase(t)
	ctx := t.Context()
	providerEntity := client.Provider.Create().
		SetName("fake").SetKind(ai.ProviderKindOpenAICompat).SetBaseURL("http://llm.test/v1").SetAPIKey("secret").
		SaveX(ctx)
	active := client.MCPServer.Create().SetName("active").SetDescription("x").SetURL("http://mcp.test/active").SaveX(ctx)
	inactive := client.MCPServer.Create().SetName("inactive").SetDescription("x").SetURL("http://mcp.test/inactive").
		SetStatus(mcpserver.StatusInactive).SaveX(ctx)
	schema := &ai.OutputSchema{Type: ai.SchemaTypeObject, Properties: map[string]*ai.OutputSchema{
		"severity": {Type: ai.SchemaTypeString, Enum: []any{"low", "high"}},
	}}
	reportId := newReport(t, client, providerEntity, func(create *ent.ReportConfigurationCreate) {
		create.SetEffort(ai.EffortHigh).SetSystemPrompt("Be strict.").SetPromptInjectionGuard(true).SetMaxSteps(7).
			AddMcpServers(active, inactive).SetExtraReviewSchema(schema)
	})
	moderator := &fakeModerator{response: &moderation.ModerationResponse{
		ReportSummary: "A rude message.",
		ReviewSummary: "It breaks the rules.",
		Verdict:       moderation.VerdictNegative,
		Extra:         map[string]any{"severity": "high"},
	}}

	if err := work(t, manager, moderator, reportId); err != nil {
		t.Fatalf("Work() error = %v", err)
	}

	want := moderation.ModerationRequest{
		Configuration: moderation.ModerationConfiguration{
			Provider:             moderation.Provider{Kind: ai.ProviderKindOpenAICompat, BaseURL: "http://llm.test/v1", APIKey: "secret"},
			Model:                "llama",
			Effort:               new(ai.EffortHigh),
			SystemPrompt:         "Be strict.",
			PromptInjectionGuard: true,
			MaxSteps:             7,
			MCPServers:           []moderation.MCPServer{{Name: "active", URL: "http://mcp.test/active"}},
			ExtraReviewSchema:    schema,
		},
		Payload: []byte(`{"message":"hi"}`),
	}
	if len(moderator.requests) != 1 || !reflect.DeepEqual(moderator.requests[0], want) {
		t.Errorf("moderator got %+v, want one request %+v", moderator.requests, want)
	}

	reportEntity := client.Report.Query().Where(report.ID(reportId)).WithReviews().OnlyX(ctx)
	if reportEntity.Status != report.StatusReviewed || reportEntity.ReviewedAt == nil {
		t.Errorf("report status = %s, reviewed at %v, want reviewed with a time", reportEntity.Status, reportEntity.ReviewedAt)
	}
	if len(reportEntity.Edges.Reviews) != 1 {
		t.Fatalf("report has %d reviews, want 1", len(reportEntity.Edges.Reviews))
	}
	review := reportEntity.Edges.Reviews[0]
	if review.ReportSummary != "A rude message." || review.ReviewSummary != "It breaks the rules." ||
		review.Status != moderation.VerdictNegative || !reflect.DeepEqual(review.Extra, map[string]any{"severity": "high"}) {
		t.Errorf("review = %+v, want the moderator's verdict", review)
	}

	attempts := client.ReportAttempt.Query().Where(reportattempt.ReportID(reportId)).AllX(ctx)
	if len(attempts) != 1 || attempts[0].Status != reportattempt.StatusSucceeded || attempts[0].Error != nil {
		t.Errorf("attempts = %+v, want one succeeded attempt without an error", attempts)
	} else if review.AttemptID != attempts[0].ID {
		t.Errorf("review attempt = %s, want %s", review.AttemptID, attempts[0].ID)
	}
}

func TestModerationWorkerStoresNoExtraWithoutASchema(t *testing.T) {
	client, manager := newTestDatabase(t)
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	reportId := newReport(t, client, providerEntity, nil)
	moderator := &fakeModerator{response: &moderation.ModerationResponse{
		ReportSummary: "r", ReviewSummary: "v", Verdict: moderation.VerdictPositive,
	}}

	if err := work(t, manager, moderator, reportId); err != nil {
		t.Fatalf("Work() error = %v", err)
	}

	review := client.Report.Query().Where(report.ID(reportId)).QueryReviews().OnlyX(t.Context())
	if review.Extra != nil {
		t.Errorf("review extra = %v, want nil", review.Extra)
	}
}

func TestModerationWorkerCutsSummariesTooLong(t *testing.T) {
	client, manager := newTestDatabase(t)
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	reportId := newReport(t, client, providerEntity, nil)
	long := strings.Repeat("é", moderation.SummaryMaxLen)
	moderator := &fakeModerator{response: &moderation.ModerationResponse{
		ReportSummary: long, ReviewSummary: "a" + long, Verdict: moderation.VerdictPositive,
	}}

	if err := work(t, manager, moderator, reportId); err != nil {
		t.Fatalf("Work() error = %v", err)
	}

	review := client.Report.Query().Where(report.ID(reportId)).QueryReviews().OnlyX(t.Context())
	for name, summary := range map[string]string{"report": review.ReportSummary, "review": review.ReviewSummary} {
		if len(summary) > moderation.SummaryMaxLen || len(summary) < moderation.SummaryMaxLen-1 || !utf8.ValidString(summary) {
			t.Errorf("%s summary has %d bytes (valid UTF-8: %t), want it cut to at most %d at a rune boundary",
				name, len(summary), utf8.ValidString(summary), moderation.SummaryMaxLen)
		}
	}
}

func TestModerationWorkerSkipsAReportNoLongerPending(t *testing.T) {
	client, manager := newTestDatabase(t)
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	reportId := newReport(t, client, providerEntity, nil)
	moderator := &fakeModerator{response: &moderation.ModerationResponse{
		ReportSummary: "r", ReviewSummary: "v", Verdict: moderation.VerdictPositive,
	}}

	for range 2 {
		if err := work(t, manager, moderator, reportId); err != nil {
			t.Fatalf("Work() error = %v", err)
		}
	}

	if len(moderator.requests) != 1 {
		t.Errorf("moderator called %d times, want 1", len(moderator.requests))
	}
	if reviews := client.Report.Query().Where(report.ID(reportId)).QueryReviews().CountX(t.Context()); reviews != 1 {
		t.Errorf("report has %d reviews, want 1", reviews)
	}
}

func TestModerationWorkerRejectsAnInactiveProvider(t *testing.T) {
	client, manager := newTestDatabase(t)
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).
		SetStatus(provider.StatusInactive).SaveX(t.Context())
	reportId := newReport(t, client, providerEntity, nil)
	moderator := &fakeModerator{}

	err := work(t, manager, moderator, reportId)
	if !errors.Is(err, &river.JobCancelError{}) {
		t.Errorf("Work() error = %v, want the job cancelled", err)
	}
	if len(moderator.requests) != 0 {
		t.Errorf("moderator called %d times, want 0", len(moderator.requests))
	}
}

func TestModerationWorkerRecordsFailedAttempts(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		cancel   bool
		contains string
	}{
		{"permanent", fmt.Errorf("%w: unknown model", moderation.ErrPermanent), true, "permanent moderation failure: unknown model"},
		{"transient", errors.New("rate limited"), false, "rate limited"},
		{"too long", errors.New(strings.Repeat("é", 1500)), false, "éé"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, manager := newTestDatabase(t)
			providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
			reportId := newReport(t, client, providerEntity, nil)

			err := work(t, manager, &fakeModerator{err: test.err}, reportId)
			if !errors.Is(err, test.err) {
				t.Errorf("Work() error = %v, want %v", err, test.err)
			}
			if cancelled := errors.Is(err, &river.JobCancelError{}); cancelled != test.cancel {
				t.Errorf("job cancelled = %v, want %v", cancelled, test.cancel)
			}
			if status := client.Report.GetX(t.Context(), reportId).Status; status != report.StatusPending {
				t.Errorf("report status = %s, want pending", status)
			}
			attempts := client.ReportAttempt.Query().Where(reportattempt.ReportID(reportId)).AllX(t.Context())
			if len(attempts) != 1 || attempts[0].Status != reportattempt.StatusFailed || attempts[0].Error == nil {
				t.Fatalf("attempts = %+v, want one failed attempt with an error", attempts)
			}
			if attempts[0].FinishedAt.Before(attempts[0].StartedAt) {
				t.Errorf("attempt finished at %v, before it started at %v", attempts[0].FinishedAt, attempts[0].StartedAt)
			}
			message := *attempts[0].Error
			if !strings.Contains(message, test.contains) || len(message) > 2000 || !utf8.ValidString(message) {
				t.Errorf("error = %q, want valid UTF-8 of at most 2000 bytes containing %q", message, test.contains)
			}
		})
	}
}

func TestModerationWorkerSyncsToolsAndRecordsCalls(t *testing.T) {
	client, manager := newTestDatabase(t)
	ctx := t.Context()
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(ctx)
	server := client.MCPServer.Create().SetName("search").SetDescription("x").SetURL("http://mcp.test/search").SaveX(ctx)
	unreached := client.MCPServer.Create().SetName("unreached").SetDescription("x").SetURL("http://mcp.test/unreached").SaveX(ctx)
	retired := client.MCPTool.Create().SetMcpServer(server).SetName("retired").SaveX(ctx)
	changed := client.MCPTool.Create().SetMcpServer(server).SetName("lookup").SetDescription("old").
		SetStatus(mcptool.StatusUnavailable).SaveX(ctx)
	untouched := client.MCPTool.Create().SetMcpServer(unreached).SetName("other").SaveX(ctx)
	reportId := newReport(t, client, providerEntity, func(create *ent.ReportConfigurationCreate) {
		create.AddMcpServers(server, unreached)
	})
	started := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	trace := moderation.ModerationTrace{
		Listings: []moderation.MCPToolListing{{Server: "search", Tools: []moderation.MCPTool{
			{Name: "lookup", Description: strings.Repeat("d", 2500), InputSchema: map[string]any{"type": "object"}},
			{Name: "history", Description: "Past reports"},
		}}},
		Calls: []moderation.MCPToolCall{
			{Server: "search", Tool: "lookup", Arguments: map[string]any{"user": "u1"}, Result: "found", StartedAt: started, FinishedAt: started.Add(time.Second)},
			{Server: "search", Tool: "history", Result: "timeout", Failed: true, StartedAt: started, FinishedAt: started.Add(time.Second)},
		},
	}
	moderator := &fakeModerator{trace: trace, response: &moderation.ModerationResponse{
		ReportSummary: "r", ReviewSummary: "v", Verdict: moderation.VerdictPositive,
	}}

	if err := work(t, manager, moderator, reportId); err != nil {
		t.Fatalf("Work() error = %v", err)
	}

	wantStatus := map[uuid.UUID]mcptool.Status{
		retired.ID:   mcptool.StatusUnavailable,
		changed.ID:   mcptool.StatusAvailable,
		untouched.ID: mcptool.StatusAvailable,
	}
	for id, want := range wantStatus {
		if got := client.MCPTool.GetX(ctx, id).Status; got != want {
			t.Errorf("tool %s status = %s, want %s", id, got, want)
		}
	}
	lookup := client.MCPTool.GetX(ctx, changed.ID)
	if len(lookup.Description) != 2000 || !reflect.DeepEqual(lookup.InputSchema, map[string]any{"type": "object"}) {
		t.Errorf("lookup = %d-byte description, schema %v; want it refreshed and truncated", len(lookup.Description), lookup.InputSchema)
	}
	history := client.MCPTool.Query().Where(mcptool.Name("history"), mcptool.McpServerID(server.ID)).OnlyX(ctx)

	review := client.Report.Query().Where(report.ID(reportId)).QueryReviews().OnlyX(ctx)
	calls := client.MCPToolCall.Query().Where(mcptoolcall.AttemptID(review.AttemptID)).
		Order(mcptoolcall.ByMcpToolID()).AllX(ctx)
	want := map[uuid.UUID]struct {
		status    mcptoolcall.Status
		result    string
		arguments map[string]any
	}{
		changed.ID: {mcptoolcall.StatusSucceeded, "found", map[string]any{"user": "u1"}},
		history.ID: {mcptoolcall.StatusFailed, "timeout", nil},
	}
	if len(calls) != len(want) {
		t.Fatalf("attempt has %d calls, want %d", len(calls), len(want))
	}
	for _, call := range calls {
		want := want[call.McpToolID]
		if call.Status != want.status || call.Result != want.result || !reflect.DeepEqual(call.Arguments, want.arguments) ||
			!call.StartedAt.Equal(started) || !call.FinishedAt.Equal(started.Add(time.Second)) {
			t.Errorf("call to tool %s = %+v, want %+v", call.McpToolID, call, want)
		}
	}
}

func TestModerationWorkerRecordsTheTokenUsageOfEveryAttempt(t *testing.T) {
	usage := moderation.Usage{InputTokens: 1200, OutputTokens: 80, ReasoningTokens: 40, CacheCreationTokens: 3, CacheReadTokens: 900}
	tests := []struct {
		name      string
		moderator *fakeModerator
		status    reportattempt.Status
	}{
		{"succeeded", &fakeModerator{trace: moderation.ModerationTrace{Usage: usage}, response: &moderation.ModerationResponse{Verdict: moderation.VerdictPositive}}, reportattempt.StatusSucceeded},
		{"failed", &fakeModerator{trace: moderation.ModerationTrace{Usage: usage}, err: errors.New("verdict failed")}, reportattempt.StatusFailed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, manager := newTestDatabase(t)
			providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
			reportId := newReport(t, client, providerEntity, nil)

			work(t, manager, test.moderator, reportId)

			attemptEntity := client.ReportAttempt.Query().Where(reportattempt.ReportID(reportId)).OnlyX(t.Context())
			got := moderation.Usage{
				InputTokens:         attemptEntity.InputTokens,
				OutputTokens:        attemptEntity.OutputTokens,
				ReasoningTokens:     attemptEntity.ReasoningTokens,
				CacheCreationTokens: attemptEntity.CacheCreationTokens,
				CacheReadTokens:     attemptEntity.CacheReadTokens,
			}
			if attemptEntity.Status != test.status || got != usage {
				t.Errorf("attempt %s with usage %+v, want %s with %+v", attemptEntity.Status, got, test.status, usage)
			}
		})
	}
}

func TestModerationWorkerRecordsTheCallsOfAFailedAttempt(t *testing.T) {
	client, manager := newTestDatabase(t)
	ctx := t.Context()
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(ctx)
	server := client.MCPServer.Create().SetName("search").SetDescription("x").SetURL("http://mcp.test/search").SaveX(ctx)
	reportId := newReport(t, client, providerEntity, func(create *ent.ReportConfigurationCreate) {
		create.AddMcpServers(server)
	})
	now := time.Now().UTC()
	moderator := &fakeModerator{err: errors.New("verdict failed"), trace: moderation.ModerationTrace{
		Listings: []moderation.MCPToolListing{{Server: "search", Tools: []moderation.MCPTool{{Name: "ban"}}}},
		Calls:    []moderation.MCPToolCall{{Server: "search", Tool: "ban", Result: "banned", StartedAt: now, FinishedAt: now}},
	}}

	if err := work(t, manager, moderator, reportId); err == nil {
		t.Fatal("Work() error = nil, want the moderation's error")
	}

	attemptEntity := client.ReportAttempt.Query().Where(reportattempt.ReportID(reportId)).OnlyX(ctx)
	calls := attemptEntity.QueryMcpToolCalls().WithMcpTool().AllX(ctx)
	if attemptEntity.Status != reportattempt.StatusFailed || len(calls) != 1 || calls[0].Edges.McpTool.Name != "ban" {
		t.Errorf("attempt %s with calls %+v, want a failed attempt with the call to ban", attemptEntity.Status, calls)
	}
}

type fakeModerator struct {
	response *moderation.ModerationResponse
	trace    moderation.ModerationTrace
	err      error
	requests []moderation.ModerationRequest
}

func (f *fakeModerator) Moderate(_ context.Context, request moderation.ModerationRequest) (*moderation.ModerationResponse, moderation.ModerationTrace, error) {
	f.requests = append(f.requests, request)
	if f.err != nil {
		return nil, f.trace, f.err
	}
	if f.response == nil {
		return nil, f.trace, errors.New("no response configured")
	}
	return f.response, f.trace, nil
}

func newTestDatabase(t *testing.T) (*ent.Client, *uow.Manager) {
	t.Helper()
	if postgresPort == 0 {
		t.Skip("initdb is not on PATH; run the tests from the dev shell")
	}
	server, err := database.Open(postgresURL("postgres"))
	if err != nil {
		t.Fatalf("connecting to the test server: %v", err)
	}
	defer server.Close()
	name := testDatabaseName(t)
	if _, err := server.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatalf("creating the test database: %v", err)
	}

	db, err := database.Open(postgresURL(name))
	if err != nil {
		t.Fatalf("opening the test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := database.Migrate(t.Context(), db); err != nil {
		t.Fatalf("migrating the test database: %v", err)
	}
	return ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, db))), uow.NewManager(db)
}

func testDatabaseName(t *testing.T) string {
	return strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_"))
}

func postgresURL(database string) string {
	return fmt.Sprintf("postgresql://postgres@localhost:%d/%s?sslmode=disable", postgresPort, database)
}

func newReport(t *testing.T, client *ent.Client, providerEntity *ent.Provider, configure func(*ent.ReportConfigurationCreate)) uuid.UUID {
	t.Helper()
	reportEntity := client.Report.Create().SetPayload([]byte(`{"message":"hi"}`)).SaveX(t.Context())
	create := client.ReportConfiguration.Create().SetReport(reportEntity).SetProvider(providerEntity).SetModel("llama").
		SetPromptInjectionGuard(false)
	if configure != nil {
		configure(create)
	}
	create.SaveX(t.Context())
	return reportEntity.ID
}

func work(t *testing.T, manager *uow.Manager, moderator moderation.Moderator, reportId uuid.UUID) error {
	t.Helper()
	worker := NewModerationWorker(manager, moderator, &recordingInserter{})
	return worker.Work(t.Context(), &river.Job[ModerationArgs]{
		JobRow: &rivertype.JobRow{ID: 1},
		Args:   ModerationArgs{ReportId: reportId},
	})
}
