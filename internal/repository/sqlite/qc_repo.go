package sqlite

import (
	"context"

	"github.com/example/seqflow/internal/domain"
)

type QCRepo struct {
	db DBTX
}

func NewQCRepo(db DBTX) *QCRepo {
	return &QCRepo{db: db}
}

func (r *QCRepo) Create(ctx context.Context, qc *domain.QualityCheck) error {
	result, err := r.db.ExecContext(ctx, `INSERT INTO quality_checks (qc_result_code, library_id, concentration, status, version, review_comment, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		qc.QCResultCode, qc.LibraryID, qc.Concentration, qc.Status, qc.Version, qc.ReviewComment, qc.CreatedAt, qc.UpdatedAt)
	if err != nil {
		return err
	}
	qc.ID, err = result.LastInsertId()
	return err
}

func (r *QCRepo) GetByID(ctx context.Context, id int64) (*domain.QualityCheck, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, qc_result_code, library_id, concentration, status, version, review_comment, created_at, updated_at FROM quality_checks WHERE id = ?`, id)
	return scanQC(row)
}

func (r *QCRepo) Update(ctx context.Context, qc *domain.QualityCheck, expectedVersion int) error {
	result, err := r.db.ExecContext(ctx, `UPDATE quality_checks SET qc_result_code=?, library_id=?, concentration=?, status=?, version=?, review_comment=?, updated_at=? WHERE id=? AND version=?`,
		qc.QCResultCode, qc.LibraryID, qc.Concentration, qc.Status, qc.Version, qc.ReviewComment, qc.UpdatedAt, qc.ID, expectedVersion)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *QCRepo) List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.QualityCheck, error) {
	query, args := buildFilterQuery(`SELECT id, qc_result_code, library_id, concentration, status, version, review_comment, created_at, updated_at FROM quality_checks`, filter)
	query += " ORDER BY created_at DESC, id ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var qcs []*domain.QualityCheck
	for rows.Next() {
		q, err := scanQC(rows)
		if err != nil {
			return nil, err
		}
		qcs = append(qcs, q)
	}
	return qcs, rows.Err()
}

func (r *QCRepo) ListByLibraryID(ctx context.Context, libraryID int64) ([]*domain.QualityCheck, error) {
	return r.List(ctx, map[string]interface{}{"library_id": libraryID}, 1000, 0)
}
