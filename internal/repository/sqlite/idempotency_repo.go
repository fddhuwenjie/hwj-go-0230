package sqlite

import (
	"context"
	"time"
)

type IdempotencyRepo struct {
	db DBTX
}

func NewIdempotencyRepo(db DBTX) *IdempotencyRepo {
	return &IdempotencyRepo{db: db}
}

func (r *IdempotencyRepo) Check(ctx context.Context, key string) (bool, error) {
	var exists int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM idempotency_keys WHERE key=?`, key).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

func (r *IdempotencyRepo) Store(ctx context.Context, key string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO idempotency_keys (key, created_at) VALUES (?,?)`, key, time.Now().UTC())
	return err
}
