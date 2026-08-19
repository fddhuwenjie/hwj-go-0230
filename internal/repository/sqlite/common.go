package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository"
)

// 通用辅助函数

func buildFilterQuery(base string, filter map[string]interface{}) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	for key, value := range filter {
		if value == nil {
			continue
		}
		conditions = append(conditions, fmt.Sprintf("%s = ?", key))
		args = append(args, value)
	}
	if len(conditions) > 0 {
		return base + " WHERE " + strings.Join(conditions, " AND "), args
	}
	return base, nil
}

func scanSample(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.Sample, error) {
	var s domain.Sample
	err := scanner.Scan(&s.ID, &s.SampleCode, &s.Name, &s.Status, &s.Version, &s.Degradation, &s.ExtractionBatch, &s.WellPosition, &s.NormalizationPlan, &s.CreatedAt, &s.UpdatedAt)
	return &s, normalizeScanError(err)
}

func scanLibrary(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.Library, error) {
	var l domain.Library
	err := scanner.Scan(&l.ID, &l.LibraryCode, &l.SampleID, &l.AdapterBatchID, &l.Status, &l.Version, &l.Concentration, &l.PoolID, &l.CreatedAt, &l.UpdatedAt)
	return &l, normalizeScanError(err)
}

func scanAdapter(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.AdapterBatch, error) {
	var a domain.AdapterBatch
	err := scanner.Scan(&a.ID, &a.BatchCode, &a.AdapterType, &a.Status, &a.Version, &a.TotalCount, &a.UsedCount, &a.CreatedAt, &a.UpdatedAt)
	return &a, normalizeScanError(err)
}

func scanRun(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.AmplificationRun, error) {
	var r domain.AmplificationRun
	var validated int
	err := scanner.Scan(&r.ID, &r.RunCode, &r.LibraryID, &r.Status, &r.Version, &r.TemperatureCurve, &validated, &r.CreatedAt, &r.UpdatedAt)
	r.ValidatedCurve = validated == 1
	return &r, normalizeScanError(err)
}

func scanQC(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.QualityCheck, error) {
	var q domain.QualityCheck
	err := scanner.Scan(&q.ID, &q.QCResultCode, &q.LibraryID, &q.Concentration, &q.Status, &q.Version, &q.ReviewComment, &q.CreatedAt, &q.UpdatedAt)
	return &q, normalizeScanError(err)
}

func scanPool(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.Pool, error) {
	var p domain.Pool
	err := scanner.Scan(&p.ID, &p.PoolCode, &p.Status, &p.Version, &p.CreatedAt, &p.UpdatedAt)
	return &p, normalizeScanError(err)
}

func scanAudit(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.AuditRecord, error) {
	var a domain.AuditRecord
	err := scanner.Scan(&a.ID, &a.ObjectType, &a.ObjectID, &a.Action, &a.Operator, &a.Context, &a.CreatedAt)
	return &a, normalizeScanError(err)
}

func scanBackgroundTask(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.BackgroundTask, error) {
	var t domain.BackgroundTask
	err := scanner.Scan(&t.ID, &t.TaskType, &t.ObjectType, &t.ObjectID, &t.Status, &t.Retries, &t.MaxRetries, &t.NextRunAt, &t.LastError, &t.CreatedAt, &t.UpdatedAt)
	return &t, normalizeScanError(err)
}

func normalizeScanError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

type Repositories struct {
	Samples     *SampleRepo
	Libraries   *LibraryRepo
	Adapters    *AdapterRepo
	Runs        *RunRepo
	QCs         *QCRepo
	Pools       *PoolRepo
	Audits      *AuditRepo
	Idempotency *IdempotencyRepo
	Background  *BackgroundRepo
	Queries     *QueryRepo
}

func NewRepositories(db *sql.DB) *repository.Repositories {
	return &repository.Repositories{
		Samples:     NewSampleRepo(db),
		Libraries:   NewLibraryRepo(db),
		Adapters:    NewAdapterRepo(db),
		Runs:        NewRunRepo(db),
		QCs:         NewQCRepo(db),
		Pools:       NewPoolRepo(db),
		Audits:      NewAuditRepo(db),
		Idempotency: NewIdempotencyRepo(db),
		Background:  NewBackgroundRepo(db),
		Queries:     NewQueryRepo(db),
	}
}

func NewRepositoriesFromTx(tx *sql.Tx) *repository.Repositories {
	return &repository.Repositories{
		Samples:     NewSampleRepo(tx),
		Libraries:   NewLibraryRepo(tx),
		Adapters:    NewAdapterRepo(tx),
		Runs:        NewRunRepo(tx),
		QCs:         NewQCRepo(tx),
		Pools:       NewPoolRepo(tx),
		Audits:      NewAuditRepo(tx),
		Idempotency: NewIdempotencyRepo(tx),
		Background:  NewBackgroundRepo(tx),
		Queries:     NewQueryRepo(tx),
	}
}
