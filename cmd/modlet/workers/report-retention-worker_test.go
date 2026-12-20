package workers

import (
	"modlet/ent/report"
	"modlet/internal/application/retention"
	"modlet/internal/application/system"
	"testing"
	"time"
)

func TestReportRetentionDeletesWhatTheSettingsSay(t *testing.T) {
	client, manager := newTestDatabase(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	newFailed := func(createdAt time.Time) {
		client.Report.Create().SetPayload([]byte(`{}`)).SetStatus(report.StatusFailed).SetCreatedAt(createdAt).ExecX(ctx)
	}
	for range retentionBatchSize + 1 {
		newFailed(now.AddDate(0, 0, -10))
	}
	newFailed(now.AddDate(0, 0, -1))
	configured := system.Configured{Settings: system.Settings{Retention: retention.Periods{Unreviewed: 3}}, Locked: map[system.Key]bool{}}

	if err := NewReportRetentionWorker(manager, configured).purge(ctx, now); err != nil {
		t.Fatalf("purge() error = %v", err)
	}

	if left := client.Report.Query().CountX(ctx); left != 1 {
		t.Errorf("%d reports left, want only the recent one, across batches", left)
	}
}

func TestReportRetentionKeepsEverythingByDefault(t *testing.T) {
	client, manager := newTestDatabase(t)
	ctx := t.Context()
	client.Report.Create().SetPayload([]byte(`{}`)).SetStatus(report.StatusFailed).SetCreatedAt(time.Now().AddDate(-20, 0, 0)).SaveX(ctx)
	configured := system.Configured{Locked: map[system.Key]bool{}}

	if err := NewReportRetentionWorker(manager, configured).purge(ctx, time.Now()); err != nil {
		t.Fatalf("purge() error = %v", err)
	}

	if left := client.Report.Query().CountX(ctx); left != 1 {
		t.Errorf("%d reports left, want the report kept", left)
	}
}
