package retention

import (
	"context"
	"fmt"
	"modlet/ent"
	"modlet/ent/predicate"
	"modlet/ent/report"
	"modlet/ent/review"
	"modlet/internal/domain/moderation"
	"time"

	"entgo.io/ent/dialect/sql"
)

// Periods are how many days reports are kept after they were registered, by
// the verdict of their latest review, with Unreviewed for failed and canceled
// reports, which have none. Zero keeps them forever.
type Periods struct {
	Positive     int
	Negative     int
	Inconclusive int
	Unreviewed   int
}

// Purge deletes up to limit reports whose period has passed, and returns how
// many it found, so a caller deleting in batches stops at a short one. Pending
// reports are never deleted, since their moderation is still to come.
func Purge(ctx context.Context, client *ent.Client, periods Periods, now time.Time, limit int) (int, error) {
	expired := expiredReports(periods, now)
	if len(expired) == 0 {
		return 0, nil
	}
	ids, err := client.Report.Query().
		Where(report.Or(expired...)).
		Order(report.ByID()).
		Limit(limit).
		IDs(ctx)
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	// The status predicate keeps a report reprocessed since it was found.
	_, err = client.Report.Delete().
		Where(report.IDIn(ids...), report.StatusNEQ(report.StatusPending)).
		Exec(ctx)
	return len(ids), err
}

func expiredReports(periods Periods, now time.Time) []predicate.Report {
	var expired []predicate.Report
	for verdict, days := range map[moderation.Verdict]int{
		moderation.VerdictPositive:     periods.Positive,
		moderation.VerdictNegative:     periods.Negative,
		moderation.VerdictInconclusive: periods.Inconclusive,
	} {
		if days > 0 {
			expired = append(expired, report.And(
				report.StatusEQ(report.StatusReviewed),
				latestVerdictIs(verdict),
				report.CreatedAtLT(cutoff(now, days)),
			))
		}
	}
	if periods.Unreviewed > 0 {
		expired = append(expired, report.And(
			report.StatusIn(report.StatusFailed, report.StatusCanceled),
			report.CreatedAtLT(cutoff(now, periods.Unreviewed)),
		))
	}
	return expired
}

func cutoff(now time.Time, days int) time.Time {
	return now.AddDate(0, 0, -days)
}

// latestVerdictIs matches reports whose latest review gave the verdict: a
// reprocessed report keeps its earlier reviews, and only the last one stands.
// Review Ids are UUIDv7, so the greatest is the latest.
func latestVerdictIs(verdict moderation.Verdict) predicate.Report {
	return func(s *sql.Selector) {
		s.Where(sql.P(func(b *sql.Builder) {
			b.WriteString(fmt.Sprintf("(SELECT %[1]s FROM %[2]s WHERE %[2]s.%[3]s = %[4]s ORDER BY %[2]s.%[5]s DESC LIMIT 1) = ",
				review.FieldStatus, review.Table, review.FieldReportID, s.C(report.FieldID), review.FieldID))
			b.Arg(string(verdict))
		}))
	}
}
