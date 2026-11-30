package workers

import (
	"modlet/ent/report"
	"modlet/ent/reportfailure"
	"modlet/internal/application/uow"
	"modlet/internal/domain/ai"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

func TestModerationSweepFailsPendingReportsWhoseJobWasAbandoned(t *testing.T) {
	client := newTestClient(t)
	pool, riverClient := newTestRiverClient(t)
	ctx := t.Context()
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(ctx)

	cancelled := newReport(t, client, providerEntity, nil)
	cancel(t, riverClient, insertModerationJob(t, riverClient, cancelled))
	discarded := newReport(t, client, providerEntity, nil)
	discard(t, pool, insertModerationJob(t, riverClient, discarded), time.Now())
	waiting := newReport(t, client, providerEntity, nil)
	insertModerationJob(t, riverClient, waiting)
	longAgo := newReport(t, client, providerEntity, nil)
	discard(t, pool, insertModerationJob(t, riverClient, longAgo), time.Now().Add(-6*24*time.Hour))
	reviewed := newReport(t, client, providerEntity, nil)
	client.Report.UpdateOneID(reviewed).SetStatus(report.StatusReviewed).ExecX(ctx)
	cancel(t, riverClient, insertModerationJob(t, riverClient, reviewed))

	worker := NewModerationSweepWorker(uow.NewManager(client))
	for range 2 {
		if err := worker.sweep(ctx, riverClient); err != nil {
			t.Fatalf("sweep() error = %v", err)
		}
	}

	rescued := "moderation gave up after 25 attempts: Stuck job rescued by JobRescuer"
	want := map[uuid.UUID]struct {
		status report.Status
		final  string
	}{
		cancelled: {report.StatusFailed, "moderation stopped after a permanent failure"},
		discarded: {report.StatusFailed, rescued},
		waiting:   {report.StatusPending, ""},
		longAgo:   {report.StatusFailed, rescued},
		reviewed:  {report.StatusReviewed, ""},
	}
	for reportId, want := range want {
		if got := client.Report.GetX(ctx, reportId).Status; got != want.status {
			t.Errorf("report %s status = %s, want %s", reportId, got, want.status)
		}
		var descriptions []string
		for _, failure := range client.ReportFailure.Query().Where(reportfailure.ReportID(reportId), reportfailure.KindEQ(reportfailure.KindFinal)).AllX(ctx) {
			descriptions = append(descriptions, failure.Description)
		}
		if want.final == "" && len(descriptions) != 0 || want.final != "" && !slices.Equal(descriptions, []string{want.final}) {
			t.Errorf("report %s final failures = %q, want %q", reportId, descriptions, want.final)
		}
	}
}

func newTestRiverClient(t *testing.T) (*pgxpool.Pool, *river.Client[pgx.Tx]) {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), postgresURL(testDatabaseName(t)))
	if err != nil {
		t.Fatalf("opening the river pool: %v", err)
	}
	t.Cleanup(pool.Close)
	migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		t.Fatalf("creating the river migrator: %v", err)
	}
	if _, err := migrator.Migrate(t.Context(), rivermigrate.DirectionUp, nil); err != nil {
		t.Fatalf("migrating river: %v", err)
	}
	riverClient, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatalf("creating the river client: %v", err)
	}
	return pool, riverClient
}

func insertModerationJob(t *testing.T, riverClient *river.Client[pgx.Tx], reportId uuid.UUID) int64 {
	t.Helper()
	result, err := riverClient.Insert(t.Context(), ModerationArgs{ReportId: reportId}, nil)
	if err != nil {
		t.Fatalf("inserting the moderation job: %v", err)
	}
	return result.Job.ID
}

// discard stands in for River's rescuer, which discards a job without any
// worker running it.
func discard(t *testing.T, pool *pgxpool.Pool, jobId int64, at time.Time) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `
		UPDATE river_job SET state = 'discarded', finalized_at = $2, attempt = 25,
			errors = ARRAY[jsonb_build_object('at', $2::timestamptz, 'attempt', 25, 'error', 'Stuck job rescued by JobRescuer')]
		WHERE id = $1`, jobId, at)
	if err != nil {
		t.Fatalf("discarding job %d: %v", jobId, err)
	}
}

func cancel(t *testing.T, riverClient *river.Client[pgx.Tx], jobId int64) {
	t.Helper()
	if _, err := riverClient.JobCancel(t.Context(), jobId); err != nil {
		t.Fatalf("cancelling job %d: %v", jobId, err)
	}
}
