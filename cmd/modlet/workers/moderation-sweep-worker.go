package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"modlet/ent/report"
	appnotification "modlet/internal/application/notification"
	"modlet/internal/application/uow"
	"modlet/internal/domain/notification"

	"charm.land/log/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// SweepQueue keeps sweeps apart from moderation, whose minutes-long jobs could
// otherwise hold every worker and delay them.
const SweepQueue = "sweep"

type ModerationSweepArgs struct{}

func (ModerationSweepArgs) Kind() string {
	return "moderation_sweep"
}

// InsertOpts allows a single attempt, because the next periodic sweep comes
// sooner than a retry would.
func (ModerationSweepArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: SweepQueue, MaxAttempts: 1}
}

const sweepPageSize = 1000

// ModerationSweepWorker fails the reports whose moderation job River gave up
// on: cancelled by the worker for a permanent failure, out of attempts, or
// discarded by River's rescuer after a crash, which no worker ever sees.
type ModerationSweepWorker struct {
	uow      *uow.Manager
	inserter JobInserter
	river.WorkerDefaults[ModerationSweepArgs]
}

func NewModerationSweepWorker(uow *uow.Manager, inserter JobInserter) *ModerationSweepWorker {
	return &ModerationSweepWorker{uow: uow, inserter: inserter}
}

func (w *ModerationSweepWorker) Work(ctx context.Context, job *river.Job[ModerationSweepArgs]) error {
	client, err := river.ClientFromContextSafely[pgx.Tx](ctx)
	if err != nil {
		return err
	}
	return w.sweep(ctx, client)
}

func (w *ModerationSweepWorker) sweep(ctx context.Context, client *river.Client[pgx.Tx]) error {
	abandoned, err := abandonedModerations(ctx, client)
	if err != nil {
		return err
	}
	if len(abandoned) == 0 {
		return nil
	}
	return w.fail(ctx, abandoned)
}

// abandonedModerations looks at every job River still keeps, however long ago
// it ended, so sweeps that run late never miss one; matching only pending
// reports keeps the ones already failed out of every later sweep. A report
// with a live moderation job is skipped, because it was reprocessed after an
// earlier job was abandoned, and that job no longer speaks for it.
func abandonedModerations(ctx context.Context, client *river.Client[pgx.Tx]) ([]uuid.UUID, error) {
	params := river.NewJobListParams().
		Kinds(ModerationArgs{}.Kind()).
		States(rivertype.JobStateCancelled, rivertype.JobStateDiscarded).
		Where(
			"EXISTS (SELECT 1 FROM reports WHERE reports.id = (river_job.args->>'report_id')::uuid AND reports.status = @pending)"+
				" AND NOT EXISTS (SELECT 1 FROM river_job AS live WHERE live.kind = river_job.kind"+
				" AND live.args->>'report_id' = river_job.args->>'report_id' AND live.finalized_at IS NULL)",
			river.NamedArgs{"pending": report.StatusPending.String()},
		).
		OrderBy(river.JobListOrderByID, river.SortOrderAsc).
		First(sweepPageSize)

	var abandoned []uuid.UUID
	for {
		result, err := client.JobList(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("listing abandoned moderation jobs: %w", err)
		}
		for _, job := range result.Jobs {
			var args ModerationArgs
			if err := json.Unmarshal(job.EncodedArgs, &args); err != nil {
				return nil, fmt.Errorf("decoding the arguments of job %d: %w", job.ID, err)
			}
			abandoned = append(abandoned, args.ReportId)
		}
		if len(result.Jobs) < sweepPageSize {
			return abandoned, nil
		}
		params = params.After(result.LastCursor)
	}
}

func (w *ModerationSweepWorker) fail(ctx context.Context, abandoned []uuid.UUID) error {
	return w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		failing, err := client.Report.Query().
			Where(report.IDIn(abandoned...), report.StatusEQ(report.StatusPending)).
			IDs(ctx)
		if err != nil || len(failing) == 0 {
			return err
		}
		err = client.Report.Update().
			Where(report.IDIn(failing...)).
			SetStatus(report.StatusFailed).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("failing the reports whose moderation was abandoned: %w", err)
		}
		for _, reportId := range failing {
			if err := NotifyWebhooks(ctx, w.inserter, appnotification.Event{Type: notification.EventReportFailed, ReportId: reportId}); err != nil {
				return err
			}
		}
		log.Infof("failed %d reports whose moderation was abandoned", len(failing))
		return nil
	})
}

// IndexModerationJobs indexes the jobs by kind and report, which the sweep
// compares to tell a report still moderated by a live job. River owns its job
// table and creates it after modlet's migrations have run, so the index can't
// be one of them: it is created after River's own, and only once.
func IndexModerationJobs(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, "CREATE INDEX IF NOT EXISTS river_job_kind_report_id ON river_job (kind, (args->>'report_id'))")
	if err != nil {
		return fmt.Errorf("indexing the moderation jobs by report: %w", err)
	}
	return nil
}
