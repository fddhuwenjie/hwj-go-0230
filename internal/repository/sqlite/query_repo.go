package sqlite

import (
	"context"

	"github.com/example/seqflow/internal/repository"
)

type QueryRepo struct {
	db DBTX
}

func NewQueryRepo(db DBTX) *QueryRepo {
	return &QueryRepo{db: db}
}

func (r *QueryRepo) LowQCInPools(ctx context.Context, limit, offset int) ([]*repository.LowQCPoolRecord, error) {
	query := `
		SELECT l.id, l.library_code, l.sample_id, s.sample_code, q.concentration, p.id, p.pool_code
		FROM libraries l
		JOIN samples s ON l.sample_id = s.id
		JOIN quality_checks q ON q.library_id = l.id
		JOIN pools p ON l.pool_id = p.id
		WHERE l.pool_id IS NOT NULL AND q.concentration < 5.0
		ORDER BY q.concentration ASC, l.id ASC
		LIMIT ? OFFSET ?`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []*repository.LowQCPoolRecord
	for rows.Next() {
		var rec repository.LowQCPoolRecord
		if err := rows.Scan(&rec.LibraryID, &rec.LibraryCode, &rec.SampleID, &rec.SampleCode, &rec.Concentration, &rec.PoolID, &rec.PoolCode); err != nil {
			return nil, err
		}
		records = append(records, &rec)
	}
	return records, rows.Err()
}

func (r *QueryRepo) AdapterReuse(ctx context.Context, limit, offset int) ([]*repository.AdapterReuseRecord, error) {
	query := `
		SELECT a.id, a.batch_code, p.id, p.pool_code, COUNT(*) as reuse_count, GROUP_CONCAT(ar.run_code, ',') as run_batch
		FROM adapter_batches a
		JOIN libraries l ON l.adapter_batch_id = a.id
		JOIN pools p ON l.pool_id = p.id
		LEFT JOIN amplification_runs ar ON ar.library_id = l.id
		GROUP BY a.id, p.id
		HAVING COUNT(*) > 1
		ORDER BY reuse_count DESC, a.id ASC, p.id ASC
		LIMIT ? OFFSET ?`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []*repository.AdapterReuseRecord
	for rows.Next() {
		var rec repository.AdapterReuseRecord
		if err := rows.Scan(&rec.AdapterBatchID, &rec.AdapterBatchCode, &rec.PoolID, &rec.PoolCode, &rec.ReuseCount, &rec.RunBatch); err != nil {
			return nil, err
		}
		records = append(records, &rec)
	}
	return records, rows.Err()
}
