package sqlite

import (
	"context"
	"time"

	"github.com/example/seqflow/internal/domain"
)

type BackgroundRepo struct {
	db DBTX
}

func NewBackgroundRepo(db DBTX) *BackgroundRepo {
	return &BackgroundRepo{db: db}
}

func (r *BackgroundRepo) Create(ctx context.Context, task *domain.BackgroundTask) error {
	result, err := r.db.ExecContext(ctx, `INSERT INTO background_tasks (task_type, object_type, object_id, status, retries, max_retries, next_run_at, last_error, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		task.TaskType, task.ObjectType, task.ObjectID, task.Status, task.Retries, task.MaxRetries, task.NextRunAt, task.LastError, task.CreatedAt, task.UpdatedAt)
	if err != nil {
		return err
	}
	task.ID, err = result.LastInsertId()
	return err
}

func (r *BackgroundRepo) GetByID(ctx context.Context, id int64) (*domain.BackgroundTask, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, task_type, object_type, object_id, status, retries, max_retries, next_run_at, last_error, created_at, updated_at FROM background_tasks WHERE id = ?`, id)
	return scanBackgroundTask(row)
}

func (r *BackgroundRepo) Update(ctx context.Context, task *domain.BackgroundTask) error {
	_, err := r.db.ExecContext(ctx, `UPDATE background_tasks SET status=?, retries=?, max_retries=?, next_run_at=?, last_error=?, updated_at=? WHERE id=?`,
		task.Status, task.Retries, task.MaxRetries, task.NextRunAt, task.LastError, task.UpdatedAt, task.ID)
	return err
}

func (r *BackgroundRepo) List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.BackgroundTask, error) {
	query, args := buildFilterQuery(`SELECT id, task_type, object_type, object_id, status, retries, max_retries, next_run_at, last_error, created_at, updated_at FROM background_tasks`, filter)
	query += " ORDER BY next_run_at ASC, id ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []*domain.BackgroundTask
	for rows.Next() {
		t, err := scanBackgroundTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (r *BackgroundRepo) ListDueTasks(ctx context.Context, now time.Time) ([]*domain.BackgroundTask, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, task_type, object_type, object_id, status, retries, max_retries, next_run_at, last_error, created_at, updated_at FROM background_tasks WHERE status = ? AND next_run_at <= ? ORDER BY next_run_at ASC, id ASC`, "PENDING", now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []*domain.BackgroundTask
	for rows.Next() {
		task, err := scanBackgroundTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}
