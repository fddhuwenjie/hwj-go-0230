package repository

import (
	"context"
	"time"

	"github.com/example/seqflow/internal/domain"
)

// 仓储接口
type SampleRepository interface {
	Create(ctx context.Context, sample *domain.Sample) error
	GetByID(ctx context.Context, id int64) (*domain.Sample, error)
	Update(ctx context.Context, sample *domain.Sample, expectedVersion int) error
	List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.Sample, error)
	ListByIDs(ctx context.Context, ids []int64) ([]*domain.Sample, error)
}

type LibraryRepository interface {
	Create(ctx context.Context, lib *domain.Library) error
	GetByID(ctx context.Context, id int64) (*domain.Library, error)
	Update(ctx context.Context, lib *domain.Library, expectedVersion int) error
	List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.Library, error)
	ListByPoolID(ctx context.Context, poolID int64) ([]*domain.Library, error)
	ListBySampleID(ctx context.Context, sampleID int64) ([]*domain.Library, error)
}

type AdapterBatchRepository interface {
	Create(ctx context.Context, adapter *domain.AdapterBatch) error
	GetByID(ctx context.Context, id int64) (*domain.AdapterBatch, error)
	Update(ctx context.Context, adapter *domain.AdapterBatch, expectedVersion int) error
	List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.AdapterBatch, error)
}

type AmplificationRunRepository interface {
	Create(ctx context.Context, run *domain.AmplificationRun) error
	GetByID(ctx context.Context, id int64) (*domain.AmplificationRun, error)
	Update(ctx context.Context, run *domain.AmplificationRun, expectedVersion int) error
	List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.AmplificationRun, error)
}

type QualityCheckRepository interface {
	Create(ctx context.Context, qc *domain.QualityCheck) error
	GetByID(ctx context.Context, id int64) (*domain.QualityCheck, error)
	Update(ctx context.Context, qc *domain.QualityCheck, expectedVersion int) error
	List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.QualityCheck, error)
	ListByLibraryID(ctx context.Context, libraryID int64) ([]*domain.QualityCheck, error)
}

type PoolRepository interface {
	Create(ctx context.Context, pool *domain.Pool) error
	GetByID(ctx context.Context, id int64) (*domain.Pool, error)
	Update(ctx context.Context, pool *domain.Pool, expectedVersion int) error
	List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.Pool, error)
	AddLibraryMembership(ctx context.Context, poolID int64, library *domain.Library, volume float64, expectedVersion int) error
	RemoveLibrary(ctx context.Context, poolID, libraryID int64) error
	RecordSequencingHandoff(ctx context.Context, handoff *domain.SequencingHandoff) error
}

type AuditRepository interface {
	Append(ctx context.Context, record *domain.AuditRecord) error
	List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.AuditRecord, error)
}

type IdempotencyRepository interface {
	Check(ctx context.Context, key string) (bool, error)
	Store(ctx context.Context, key string) error
}

type BackgroundTaskRepository interface {
	Create(ctx context.Context, task *domain.BackgroundTask) error
	GetByID(ctx context.Context, id int64) (*domain.BackgroundTask, error)
	Update(ctx context.Context, task *domain.BackgroundTask) error
	List(ctx context.Context, filter map[string]interface{}, limit, offset int) ([]*domain.BackgroundTask, error)
	ListDueTasks(ctx context.Context, now time.Time) ([]*domain.BackgroundTask, error)
}

type QueryRepository interface {
	LowQCInPools(ctx context.Context, limit, offset int) ([]*LowQCPoolRecord, error)
	AdapterReuse(ctx context.Context, limit, offset int) ([]*AdapterReuseRecord, error)
}

// 复合仓储接口
type Repositories struct {
	Samples     SampleRepository
	Libraries   LibraryRepository
	Adapters    AdapterBatchRepository
	Runs        AmplificationRunRepository
	QCs         QualityCheckRepository
	Pools       PoolRepository
	Audits      AuditRepository
	Idempotency IdempotencyRepository
	Background  BackgroundTaskRepository
	Queries     QueryRepository
}

type LowQCPoolRecord struct {
	LibraryID     int64   `json:"library_id"`
	LibraryCode   string  `json:"library_code"`
	SampleID      int64   `json:"sample_id"`
	SampleCode    string  `json:"sample_code"`
	Concentration float64 `json:"concentration"`
	PoolID        int64   `json:"pool_id"`
	PoolCode      string  `json:"pool_code"`
}

type AdapterReuseRecord struct {
	AdapterBatchID   int64  `json:"adapter_batch_id"`
	AdapterBatchCode string `json:"adapter_batch_code"`
	PoolID           int64  `json:"pool_id"`
	PoolCode         string `json:"pool_code"`
	ReuseCount       int    `json:"reuse_count"`
	RunBatch         string `json:"run_batch"`
}
