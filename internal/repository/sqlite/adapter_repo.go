package sqlite

import (
	"context"

	"github.com/example/seqflow/internal/domain"
)

type AdapterRepo struct {
	db DBTX
}

func NewAdapterRepo(db DBTX) *AdapterRepo {
	return &AdapterRepo{db: db}
}

func (r *AdapterRepo) Create(ctx context.Context, a *domain.AdapterBatch) error {
	result, err := r.db.ExecContext(ctx, `INSERT INTO adapter_batches (batch_code, adapter_type, status, version, total_count, used_count, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		a.BatchCode, a.AdapterType, a.Status, a.Version, a.TotalCount, a.UsedCount, a.CreatedAt, a.UpdatedAt)
	if err != nil {
		return err
	}
	a.ID, err = result.LastInsertId()
	return err
}

func (r *AdapterRepo) GetByID(ctx context.Context, id int64) (*domain.AdapterBatch, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, batch_code, adapter_type, status, version, total_count, used_count, created_at, updated_at FROM adapter_batches WHERE id = ?`, id)
	return scanAdapter(row)
}

func (r *AdapterRepo) Update(ctx context.Context, a *domain.AdapterBatch, expectedVersion int) error {
	result, err := r.db.ExecContext(ctx, `UPDATE adapter_batches SET batch_code=?, adapter_type=?, status=?, version=?, total_count=?, used_count=?, updated_at=? WHERE id=? AND version=?`,
		a.BatchCode, a.AdapterType, a.Status, a.Version, a.TotalCount, a.UsedCount, a.UpdatedAt, a.ID, expectedVersion)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *AdapterRepo) List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.AdapterBatch, error) {
	query, args := buildFilterQuery(`SELECT id, batch_code, adapter_type, status, version, total_count, used_count, created_at, updated_at FROM adapter_batches`, filter)
	query += " ORDER BY created_at DESC, id ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var adapters []*domain.AdapterBatch
	for rows.Next() {
		a, err := scanAdapter(rows)
		if err != nil {
			return nil, err
		}
		adapters = append(adapters, a)
	}
	return adapters, rows.Err()
}
