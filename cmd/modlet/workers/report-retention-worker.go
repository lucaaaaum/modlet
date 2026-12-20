package workers

import (
	"context"
	"modlet/internal/application/retention"
	"modlet/internal/application/system"
	"modlet/internal/application/uow"
	"time"

	"charm.land/log/v2"
	"github.com/riverqueue/river"
)

// RetentionQueue keeps retention apart from moderation, whose minutes-long
// jobs could otherwise hold every worker and delay it.
const RetentionQueue = "retention"

// RetentionInterval is how often expired reports are deleted: an hour keeps
// each run small and a report at most an hour past its period.
const RetentionInterval = time.Hour

type ReportRetentionArgs struct{}

func (ReportRetentionArgs) Kind() string {
	return "report_retention"
}

// InsertOpts allows a single attempt, because the next periodic run comes
// sooner than a retry would.
func (ReportRetentionArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: RetentionQueue, MaxAttempts: 1}
}

// retentionBatchSize bounds each delete's transaction, since a report takes
// its configuration, reviews, attempts and tool calls along.
const retentionBatchSize = 500

// ReportRetentionWorker deletes the reports kept past the retention periods of
// the system settings.
type ReportRetentionWorker struct {
	uow        *uow.Manager
	configured system.Configured
	river.WorkerDefaults[ReportRetentionArgs]
}

func NewReportRetentionWorker(uow *uow.Manager, configured system.Configured) *ReportRetentionWorker {
	return &ReportRetentionWorker{uow: uow, configured: configured}
}

func (w *ReportRetentionWorker) Work(ctx context.Context, job *river.Job[ReportRetentionArgs]) error {
	return w.purge(ctx, time.Now())
}

func (w *ReportRetentionWorker) purge(ctx context.Context, now time.Time) error {
	var periods retention.Periods
	err := w.uow.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		settings, err := system.Current(ctx, client, w.configured)
		periods = settings.Retention
		return err
	})
	if err != nil || periods == (retention.Periods{}) {
		return err
	}

	deleted := 0
	for {
		var found int
		err := w.uow.Write(ctx, func(ctx context.Context) error {
			client, err := uow.Client(ctx)
			if err != nil {
				return err
			}
			found, err = retention.Purge(ctx, client, periods, now, retentionBatchSize)
			return err
		})
		if err != nil {
			return err
		}
		deleted += found
		if found < retentionBatchSize {
			break
		}
	}
	if deleted > 0 {
		log.Info("deleted reports past their retention period", "count", deleted)
	}
	return nil
}
