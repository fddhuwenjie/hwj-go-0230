package sqlite

import (
	"context"

	"github.com/example/seqflow/internal/domain"
)

type AuditRepo struct {
	db DBTX
}

func NewAuditRepo(db DBTX) *AuditRepo {
	return &AuditRepo{db: db}
}

func (r *AuditRepo) Append(ctx context.Context, record *domain.AuditRecord) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO audit_records (object_type, object_id, action, operator, context, created_at) VALUES (?,?,?,?,?,?)`,
		record.ObjectType, record.ObjectID, record.Action, record.Operator, record.Context, record.CreatedAt)
	return err
}

func (r *AuditRepo) List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.AuditRecord, error) {
	query, args := buildFilterQuery(`SELECT id, object_type, object_id, action, operator, context, created_at FROM audit_records`, filter)
	query += " ORDER BY created_at DESC, id ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []*domain.AuditRecord
	for rows.Next() {
		rec, err := scanAudit(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}
