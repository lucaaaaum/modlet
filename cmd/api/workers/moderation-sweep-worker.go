package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/ent/reportfailure"
	"modlet/internal/application/uow"

	"charm.land/log/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
	uow *uow.Manager
	river.WorkerDefaults[ModerationSweepArgs]
}

func NewModerationSweepWorker(uow *uow.Manager) *ModerationSweepWorker {
	return &ModerationSweepWorker{uow: uow}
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

// abandonedModeration is a pending report whose moderation job River gave up
// on, with why it did.
type abandonedModeration struct {
	reportId    uuid.UUID
	description string
}

// abandonedModerations looks at every job River still keeps, however long ago
// it ended, so sweeps that run late never miss one; matching only pending
// reports keeps the ones already failed out of every later sweep.
func abandonedModerations(ctx context.Context, client *river.Client[pgx.Tx]) ([]abandonedModeration, error) {
	params := river.NewJobListParams().
		Kinds(ModerationArgs{}.Kind()).
		States(rivertype.JobStateCancelled, rivertype.JobStateDiscarded).
		Where(
			"EXISTS (SELECT 1 FROM reports WHERE reports.id = (river_job.args->>'report_id')::uuid AND reports.status = @pending)",
			river.NamedArgs{"pending": report.StatusPending.String()},
		).
		OrderBy(river.JobListOrderByID, river.SortOrderAsc).
		First(sweepPageSize)

	var abandoned []abandonedModeration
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
			abandoned = append(abandoned, abandonedModeration{reportId: args.ReportId, description: finalFailureDescription(job)})
		}
		if len(result.Jobs) < sweepPageSize {
			return abandoned, nil
		}
		params = params.After(result.LastCursor)
	}
}

// finalFailureDescription repeats the job's last error only for a discarded
// job, whose last attempt may have crashed without recording a failure; a
// cancelled one follows the attempt failure that already tells why.
func finalFailureDescription(job *rivertype.JobRow) string {
	if job.State == rivertype.JobStateCancelled {
		return "moderation stopped after a permanent failure"
	}
	description := fmt.Sprintf("moderation gave up after %d attempts", job.Attempt)
	if len(job.Errors) == 0 {
		return description
	}
	return description + ": " + job.Errors[len(job.Errors)-1].Error
}

func (w *ModerationSweepWorker) fail(ctx context.Context, abandoned []abandonedModeration) error {
	return w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		failed := 0
		for _, moderation := range abandoned {
			err := client.Report.UpdateOneID(moderation.reportId).
				Where(report.StatusEQ(report.StatusPending)).
				SetStatus(report.StatusFailed).
				Exec(ctx)
			if ent.IsNotFound(err) {
				continue
			}
			if err != nil {
				return fmt.Errorf("failing report %s: %w", moderation.reportId, err)
			}
			err = client.ReportFailure.Create().
				SetReportID(moderation.reportId).
				SetKind(reportfailure.KindFinal).
				SetDescription(moderation.description).
				Exec(ctx)
			if err != nil {
				return fmt.Errorf("recording the final failure of report %s: %w", moderation.reportId, err)
			}
			failed++
		}
		if failed > 0 {
			log.Infof("failed %d reports whose moderation was abandoned", failed)
		}
		return nil
	})
}
