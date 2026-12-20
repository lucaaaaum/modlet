package workers

import (
	"modlet/ent"
	"modlet/ent/report"
	"modlet/internal/domain/ai"
	"modlet/internal/domain/notification"
	"modlet/internal/infrastructure/database/databasetest"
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
	client, manager := newTestDatabase(t)
	pool, riverClient := newTestRiverClient(t)
	ctx := t.Context()
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(ctx)

	hook := client.Webhook.Create().SetName("hook").SetURL("https://hook.test").SetSecret("whsec_c2VjcmV0").SaveX(ctx)
	cancelled := newReport(t, client, providerEntity, func(create *ent.ReportConfigurationCreate) { create.AddWebhooks(hook) })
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
	reprocessed := newReport(t, client, providerEntity, nil)
	discard(t, pool, insertModerationJob(t, riverClient, reprocessed), time.Now())
	insertModerationJob(t, riverClient, reprocessed)

	inserter := &recordingInserter{}
	worker := NewModerationSweepWorker(manager, inserter)
	for range 2 {
		if err := worker.sweep(ctx, riverClient); err != nil {
			t.Fatalf("sweep() error = %v", err)
		}
	}

	want := map[uuid.UUID]report.Status{
		cancelled:   report.StatusFailed,
		discarded:   report.StatusFailed,
		waiting:     report.StatusPending,
		longAgo:     report.StatusFailed,
		reviewed:    report.StatusReviewed,
		reprocessed: report.StatusPending,
	}
	for reportId, want := range want {
		if got := client.Report.GetX(ctx, reportId).Status; got != want {
			t.Errorf("report %s status = %s, want %s", reportId, got, want)
		}
	}

	deliveries := inserter.deliveries(t, client)
	if len(deliveries) != 1 || deliveries[0].webhookId != hook.ID || deliveries[0].event.Type != notification.EventReportFailed ||
		deliveries[0].event.Data.Report.Id != cancelled {
		t.Errorf("deliveries = %+v, want one report.failed delivery of the cancelled report to its webhook", deliveries)
	}
}

func newTestRiverClient(t *testing.T) (*pgxpool.Pool, *river.Client[pgx.Tx]) {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), databasetest.URL(t))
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
	if err := IndexModerationJobs(t.Context(), pool); err != nil {
		t.Fatalf("indexing the moderation jobs: %v", err)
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

func TestIndexModerationJobsCanRunAgain(t *testing.T) {
	newTestDatabase(t)
	pool, _ := newTestRiverClient(t)

	if err := IndexModerationJobs(t.Context(), pool); err != nil {
		t.Fatalf("IndexModerationJobs() a second time error = %v", err)
	}
	var count int
	err := pool.QueryRow(t.Context(),
		"SELECT count(*) FROM pg_indexes WHERE tablename = 'river_job' AND indexname = 'river_job_kind_report_id'").Scan(&count)
	if err != nil {
		t.Fatalf("looking for the index: %v", err)
	}
	if count != 1 {
		t.Errorf("found %d river_job_kind_report_id indexes, want 1", count)
	}
}

func TestModerationSweepNeedsTheRiverClient(t *testing.T) {
	if err := NewModerationSweepWorker(nil, nil).Work(t.Context(), nil); err == nil {
		t.Error("Work() error = nil outside River, want it refused")
	}
}
