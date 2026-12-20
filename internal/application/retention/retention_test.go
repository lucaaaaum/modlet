package retention

import (
	"modlet/ent"
	"modlet/ent/report"
	_ "modlet/ent/runtime"
	"modlet/internal/domain/moderation"
	"modlet/internal/infrastructure/database/databasetest"
	"slices"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
)

func TestMain(m *testing.M) {
	databasetest.Main(m)
}

var now = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func TestPurgeDeletesTheReportsPastTheirPeriod(t *testing.T) {
	client := newTestClient(t)
	daysAgo := func(days int) time.Time { return now.AddDate(0, 0, -days) }
	reviewed := func(createdAt time.Time, verdicts ...moderation.Verdict) uuid.UUID {
		return newReport(t, client, report.StatusReviewed, createdAt, verdicts...)
	}
	oldPositive := reviewed(daysAgo(40), moderation.VerdictPositive)
	newPositive := reviewed(daysAgo(20), moderation.VerdictPositive)
	oldNegative := reviewed(daysAgo(8), moderation.VerdictNegative)
	newNegative := reviewed(daysAgo(6), moderation.VerdictNegative)
	oldInconclusive := reviewed(daysAgo(400), moderation.VerdictInconclusive)
	nowPositive := reviewed(daysAgo(8), moderation.VerdictNegative, moderation.VerdictPositive)
	nowNegative := reviewed(daysAgo(8), moderation.VerdictPositive, moderation.VerdictNegative)
	oldFailed := newReport(t, client, report.StatusFailed, daysAgo(3))
	oldCanceled := newReport(t, client, report.StatusCanceled, daysAgo(3))
	newFailed := newReport(t, client, report.StatusFailed, daysAgo(1))
	oldPending := newReport(t, client, report.StatusPending, daysAgo(4000))
	reprocessed := newReport(t, client, report.StatusPending, daysAgo(40), moderation.VerdictPositive)

	periods := Periods{Positive: 30, Negative: 7, Unreviewed: 2}
	found, err := Purge(t.Context(), client, periods, now, 100)
	if err != nil {
		t.Fatalf("Purge() error = %v", err)
	}

	deleted := []uuid.UUID{oldPositive, oldNegative, nowNegative, oldFailed, oldCanceled}
	if found != len(deleted) {
		t.Errorf("Purge() = %d, want %d", found, len(deleted))
	}
	for _, id := range []uuid.UUID{oldPositive, newPositive, oldNegative, newNegative, oldInconclusive, nowPositive, nowNegative, oldFailed, oldCanceled, newFailed, oldPending, reprocessed} {
		exists := client.Report.Query().Where(report.ID(id)).ExistX(t.Context())
		if want := !slices.Contains(deleted, id); exists != want {
			t.Errorf("report %s exists = %v, want %v", id, exists, want)
		}
	}
}

func TestPurgeDeletesInBatches(t *testing.T) {
	client := newTestClient(t)
	for range 5 {
		newReport(t, client, report.StatusFailed, now.AddDate(-1, 0, 0))
	}
	periods := Periods{Unreviewed: 1}

	var batches []int
	for {
		found, err := Purge(t.Context(), client, periods, now, 2)
		if err != nil {
			t.Fatalf("Purge() error = %v", err)
		}
		batches = append(batches, found)
		if found < 2 {
			break
		}
	}

	if want := []int{2, 2, 1}; !slices.Equal(batches, want) {
		t.Errorf("batches = %v, want %v", batches, want)
	}
	if left := client.Report.Query().CountX(t.Context()); left != 0 {
		t.Errorf("%d reports left, want none", left)
	}
}

func TestPurgeKeepsEverythingByDefault(t *testing.T) {
	client := newTestClient(t)
	newReport(t, client, report.StatusFailed, now.AddDate(-20, 0, 0))
	newReport(t, client, report.StatusReviewed, now.AddDate(-20, 0, 0), moderation.VerdictNegative)

	found, err := Purge(t.Context(), client, Periods{}, now, 100)
	if err != nil || found != 0 {
		t.Errorf("Purge() = %d, %v, want nothing deleted", found, err)
	}
	if left := client.Report.Query().CountX(t.Context()); left != 2 {
		t.Errorf("%d reports left, want both", left)
	}
}

// newReport registers a report with a review for each verdict, in order, so
// the last one is its latest.
func newReport(t *testing.T, client *ent.Client, status report.Status, createdAt time.Time, verdicts ...moderation.Verdict) uuid.UUID {
	t.Helper()
	ctx := t.Context()
	reportEntity := client.Report.Create().SetPayload([]byte(`{}`)).SetStatus(status).SetCreatedAt(createdAt).SaveX(ctx)
	for _, verdict := range verdicts {
		attempt := client.ReportAttempt.Create().SetReport(reportEntity).SetStatus("succeeded").
			SetStartedAt(createdAt).SetFinishedAt(createdAt).SaveX(ctx)
		client.Review.Create().SetReport(reportEntity).SetAttempt(attempt).SetStatus(verdict).SaveX(ctx)
	}
	return reportEntity.ID
}

func newTestClient(t *testing.T) *ent.Client {
	t.Helper()
	return ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, databasetest.Open(t))))
}
