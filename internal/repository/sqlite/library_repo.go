package sqlite

import (
	"context"

	"github.com/example/seqflow/internal/domain"
)

type LibraryRepo struct {
	db DBTX
}

func NewLibraryRepo(db DBTX) *LibraryRepo {
	return &LibraryRepo{db: db}
}

func (r *LibraryRepo) Create(ctx context.Context, l *domain.Library) error {
	result, err := r.db.ExecContext(ctx, `INSERT INTO libraries (library_code, sample_id, adapter_batch_id, status, version, concentration, pool_id, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		l.LibraryCode, l.SampleID, l.AdapterBatchID, l.Status, l.Version, l.Concentration, l.PoolID, l.CreatedAt, l.UpdatedAt)
	if err != nil {
		return err
	}
	l.ID, err = result.LastInsertId()
	return err
}

func (r *LibraryRepo) GetByID(ctx context.Context, id int64) (*domain.Library, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, library_code, sample_id, adapter_batch_id, status, version, concentration, pool_id, created_at, updated_at FROM libraries WHERE id = ?`, id)
	return scanLibrary(row)
}

func (r *LibraryRepo) Update(ctx context.Context, l *domain.Library, expectedVersion int) error {
	result, err := r.db.ExecContext(ctx, `UPDATE libraries SET library_code=?, sample_id=?, adapter_batch_id=?, status=?, version=?, concentration=?, pool_id=?, updated_at=? WHERE id=? AND version=?`,
		l.LibraryCode, l.SampleID, l.AdapterBatchID, l.Status, l.Version, l.Concentration, l.PoolID, l.UpdatedAt, l.ID, expectedVersion)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *LibraryRepo) List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.Library, error) {
	query, args := buildFilterQuery(`SELECT id, library_code, sample_id, adapter_batch_id, status, version, concentration, pool_id, created_at, updated_at FROM libraries`, filter)
	query += " ORDER BY created_at DESC, id ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var libs []*domain.Library
	for rows.Next() {
		l, err := scanLibrary(rows)
		if err != nil {
			return nil, err
		}
		libs = append(libs, l)
	}
	return libs, rows.Err()
}

func (r *LibraryRepo) ListByPoolID(ctx context.Context, poolID int64) ([]*domain.Library, error) {
	return r.List(ctx, map[string]interface{}{"pool_id": poolID}, 1000, 0)
}

func (r *LibraryRepo) ListBySampleID(ctx context.Context, sampleID int64) ([]*domain.Library, error) {
	return r.List(ctx, map[string]interface{}{"sample_id": sampleID}, 1000, 0)
}
