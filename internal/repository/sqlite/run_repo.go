package sqlite

import (
	"context"

	"github.com/example/seqflow/internal/domain"
)

type RunRepo struct {
	db DBTX
}

func NewRunRepo(db DBTX) *RunRepo {
	return &RunRepo{db: db}
}

func (r *RunRepo) Create(ctx context.Context, run *domain.AmplificationRun) error {
	validated := 0
	if run.ValidatedCurve {
		validated = 1
	}
	result, err := r.db.ExecContext(ctx, `INSERT INTO amplification_runs (run_code, library_id, status, version, temperature_curve, validated_curve, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		run.RunCode, run.LibraryID, run.Status, run.Version, run.TemperatureCurve, validated, run.CreatedAt, run.UpdatedAt)
	if err != nil {
		return err
	}
	run.ID, err = result.LastInsertId()
	return err
}

func (r *RunRepo) GetByID(ctx context.Context, id int64) (*domain.AmplificationRun, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, run_code, library_id, status, version, temperature_curve, validated_curve, created_at, updated_at FROM amplification_runs WHERE id = ?`, id)
	return scanRun(row)
}

func (r *RunRepo) Update(ctx context.Context, run *domain.AmplificationRun, expectedVersion int) error {
	validated := 0
	if run.ValidatedCurve {
		validated = 1
	}
	result, err := r.db.ExecContext(ctx, `UPDATE amplification_runs SET run_code=?, library_id=?, status=?, version=?, temperature_curve=?, validated_curve=?, updated_at=? WHERE id=? AND version=?`,
		run.RunCode, run.LibraryID, run.Status, run.Version, run.TemperatureCurve, validated, run.UpdatedAt, run.ID, expectedVersion)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *RunRepo) List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.AmplificationRun, error) {
	query, args := buildFilterQuery(`SELECT id, run_code, library_id, status, version, temperature_curve, validated_curve, created_at, updated_at FROM amplification_runs`, filter)
	query += " ORDER BY created_at DESC, id ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []*domain.AmplificationRun
	for rows.Next() {
		ru, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		runs = append(runs, ru)
	}
	return runs, rows.Err()
}
