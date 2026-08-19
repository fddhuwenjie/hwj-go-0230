package sqlite

import (
	"context"

	"github.com/example/seqflow/internal/domain"
)

type SampleRepo struct {
	db DBTX
}

func NewSampleRepo(db DBTX) *SampleRepo {
	return &SampleRepo{db: db}
}

func (r *SampleRepo) Create(ctx context.Context, s *domain.Sample) error {
	result, err := r.db.ExecContext(ctx, `INSERT INTO samples (sample_code, name, status, version, degradation, extraction_batch, well_position, normalization_plan, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		s.SampleCode, s.Name, s.Status, s.Version, s.Degradation, s.ExtractionBatch, s.WellPosition, s.NormalizationPlan, s.CreatedAt, s.UpdatedAt)
	if err != nil {
		return err
	}
	s.ID, err = result.LastInsertId()
	return err
}

func (r *SampleRepo) GetByID(ctx context.Context, id int64) (*domain.Sample, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, sample_code, name, status, version, degradation, extraction_batch, well_position, normalization_plan, created_at, updated_at FROM samples WHERE id = ?`, id)
	return scanSample(row)
}

func (r *SampleRepo) Update(ctx context.Context, s *domain.Sample, expectedVersion int) error {
	result, err := r.db.ExecContext(ctx, `UPDATE samples SET name=?, status=?, version=?, degradation=?, extraction_batch=?, well_position=?, normalization_plan=?, updated_at=? WHERE id=? AND version=?`,
		s.Name, s.Status, s.Version, s.Degradation, s.ExtractionBatch, s.WellPosition, s.NormalizationPlan, s.UpdatedAt, s.ID, expectedVersion)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}

func (r *SampleRepo) List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.Sample, error) {
	query, args := buildFilterQuery(`SELECT id, sample_code, name, status, version, degradation, extraction_batch, well_position, normalization_plan, created_at, updated_at FROM samples`, filter)
	query += " ORDER BY created_at DESC, id ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var samples []*domain.Sample
	for rows.Next() {
		s, err := scanSample(rows)
		if err != nil {
			return nil, err
		}
		samples = append(samples, s)
	}
	return samples, rows.Err()
}

func (r *SampleRepo) ListByIDs(ctx context.Context, ids []int64) ([]*domain.Sample, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	query := "SELECT id, sample_code, name, status, version, degradation, extraction_batch, well_position, normalization_plan, created_at, updated_at FROM samples WHERE id IN (" + placeholders(len(ids)) + ")"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var samples []*domain.Sample
	for rows.Next() {
		s, err := scanSample(rows)
		if err != nil {
			return nil, err
		}
		samples = append(samples, s)
	}
	return samples, rows.Err()
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	str := "?"
	for i := 1; i < n; i++ {
		str += ",?"
	}
	return str
}
