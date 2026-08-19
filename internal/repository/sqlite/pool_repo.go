package sqlite

import (
	"context"

	"github.com/example/seqflow/internal/domain"
)

type PoolRepo struct {
	db DBTX
}

func NewPoolRepo(db DBTX) *PoolRepo {
	return &PoolRepo{db: db}
}

func (r *PoolRepo) Create(ctx context.Context, p *domain.Pool) error {
	result, err := r.db.ExecContext(ctx, `INSERT INTO pools (pool_code, status, version, created_at, updated_at) VALUES (?,?,?,?,?)`,
		p.PoolCode, p.Status, p.Version, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return err
	}
	p.ID, err = result.LastInsertId()
	return err
}

func (r *PoolRepo) GetByID(ctx context.Context, id int64) (*domain.Pool, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, pool_code, status, version, created_at, updated_at FROM pools WHERE id = ?`, id)
	return scanPool(row)
}

func (r *PoolRepo) Update(ctx context.Context, p *domain.Pool, expectedVersion int) error {
	result, err := r.db.ExecContext(ctx, `UPDATE pools SET pool_code=?, status=?, version=?, updated_at=? WHERE id=? AND version=?`,
		p.PoolCode, p.Status, p.Version, p.UpdatedAt, p.ID, expectedVersion)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *PoolRepo) List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.Pool, error) {
	query, args := buildFilterQuery(`SELECT id, pool_code, status, version, created_at, updated_at FROM pools`, filter)
	query += " ORDER BY created_at DESC, id ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pools []*domain.Pool
	for rows.Next() {
		p, err := scanPool(rows)
		if err != nil {
			return nil, err
		}
		pools = append(pools, p)
	}
	return pools, rows.Err()
}

func (r *PoolRepo) AddLibraryMembership(ctx context.Context, poolID int64, library *domain.Library, volume float64, expectedVersion int) error {
	if _, err := r.db.ExecContext(ctx, `INSERT INTO pool_recipes (pool_id, library_id, volume) VALUES (?,?,?)`, poolID, library.ID, volume); err != nil {
		return err
	}
	result, err := r.db.ExecContext(ctx, `UPDATE libraries SET status=?, version=?, pool_id=?, updated_at=? WHERE id=? AND version=?`,
		library.Status, library.Version, library.PoolID, library.UpdatedAt, library.ID, expectedVersion)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *PoolRepo) RemoveLibrary(ctx context.Context, poolID, libraryID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM pool_recipes WHERE pool_id=? AND library_id=?`, poolID, libraryID)
	return err
}

func (r *PoolRepo) RecordSequencingHandoff(ctx context.Context, handoff *domain.SequencingHandoff) error {
	result, err := r.db.ExecContext(ctx, `INSERT INTO sequencing_handoffs (pool_id, operator, handoff_time, comment) VALUES (?,?,?,?)`, handoff.PoolID, handoff.Operator, handoff.HandoffTime, handoff.Comment)
	if err != nil {
		return err
	}
	handoff.ID, err = result.LastInsertId()
	return err
}
