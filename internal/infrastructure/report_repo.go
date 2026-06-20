package infrastructure

import (
	"context"
	"errors"
	"modlet/internal/domain/moderation/report"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type reportRepo struct {
	db *sqlx.DB
}

func NewReportRepo(db *sqlx.DB) *reportRepo {
	return &reportRepo{
		db: db,
	}
}

func (r *reportRepo) AddReport(ctx context.Context, report *report.Report) error {
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO reports (id, source_id, source_ref, category, severity, payload, created_at, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		report.Id, report.SourceId, report.SourceRef, report.Category, report.Severity, report.Payload, report.CreatedAt, report.Status,
	)

	if err != nil {
		return errors.New("failed to insert report: " + err.Error())
	}

	return nil
}

func (r *reportRepo) UpdateReport(ctx context.Context, report *report.Report) error {
	_, err := r.db.ExecContext(
		ctx,
		`UPDATE reports
		 SET source_id = $2, source_ref = $3, category = $4, severity = $5, payload = $6, created_at = $7, status = $8
	     WHERE id = $1`,
		report.Id, report.SourceId, report.SourceRef, report.Category, report.Severity, report.Payload, report.CreatedAt, report.Status,
	)

	if err != nil {
		return errors.New("failed to update report: " + err.Error())
	}

	return nil
}

func (r *reportRepo) RemoveReport(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(
		ctx,
		`DELETE FROM reports WHERE id = $1`,
		id,
	)

	if err != nil {
		return errors.New("failed to delete report: " + err.Error())
	}

	return nil
}

func (r *reportRepo) GetReportById(ctx context.Context, id uuid.UUID) (*report.Report, error) {
	var report report.Report
	if err := r.db.GetContext(ctx, &report, `SELECT * FROM reports WHERE id = $1`, id); err != nil {
		return nil, errors.New("failed to get report by id: " + err.Error())
	}
	return &report, nil
}

func (r *reportRepo) GetReportsBySource(ctx context.Context, sourceId uuid.UUID) ([]*report.Report, error) {
	var reports []*report.Report
	if err := r.db.SelectContext(ctx, &reports, `SELECT * FROM reports WHERE source_id = $1`, sourceId); err != nil {
		return nil, errors.New("failed to get reports by source: " + err.Error())
	}
	return reports, nil
}

func (r *reportRepo) GetReportsByCategory(ctx context.Context, categoryId uuid.UUID) ([]*report.Report, error) {
	var reports []*report.Report
	if err := r.db.SelectContext(ctx, &reports, `SELECT * FROM reports WHERE category = $1`, categoryId); err != nil {
		return nil, errors.New("failed to get reports by category: " + err.Error())
	}
	return reports, nil
}

func (r *reportRepo) GetReportsByStatus(ctx context.Context, status report.ReportStatus) ([]*report.Report, error) {
	var reports []*report.Report
	if err := r.db.SelectContext(ctx, &reports, `SELECT * FROM reports WHERE status = $1`, status); err != nil {
		return nil, errors.New("failed to get reports by status: " + err.Error())
	}
	return reports, nil
}
