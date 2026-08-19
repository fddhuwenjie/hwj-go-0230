package service

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository"
	"github.com/example/seqflow/internal/repository/sqlite"
)

// errTransientDB simulates a temporary database error during a write, the kind
// that resolves on its own (e.g. a transient lock or connection hiccup) so a
// retry against the same database file can succeed.
var errTransientDB = errors.New("simulated transient database error")

// flakyLibraryRepo wraps a LibraryRepository and fails the first N Update calls
// (the library status write), then delegates. The remaining failure count is
// shared across instances via *int32 so it survives the per-transaction repo
// rebuild inside withTransaction.
type flakyLibraryRepo struct {
	repository.LibraryRepository
	failRemaining *int32
}

func (f *flakyLibraryRepo) Update(ctx context.Context, lib *domain.Library, expectedVersion int) error {
	if atomic.AddInt32(f.failRemaining, -1) >= 0 {
		return errTransientDB
	}
	return f.LibraryRepository.Update(ctx, lib, expectedVersion)
}

func setupServiceWithDBPath(t *testing.T) (*Service, *sql.DB, string) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "seqflow.db")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlite.Migrate(db); err != nil {
		db.Close()
		t.Fatal(err)
	}
	return NewService(sqlite.NewRepositories(db), db, nil), db, dbPath
}

// buildQCCompletedLibrary runs the full library preparation chain through
// QC_COMPLETED and returns the resulting library and a freshly created DRAFT pool.
func buildQCCompletedLibrary(t *testing.T, svc *Service, ctx context.Context, code string) (*domain.Library, *domain.Pool) {
	t.Helper()
	adapter := &domain.AdapterBatch{BatchCode: "A-" + code, AdapterType: "dual", TotalCount: 8}
	if err := svc.CreateAdapter(ctx, adapter, "adapter-"+code); err != nil {
		t.Fatal(err)
	}
	sample := &domain.Sample{SampleCode: "S-" + code, Name: code, Degradation: "low"}
	if err := svc.CreateSample(ctx, sample, "sample-"+code); err != nil {
		t.Fatal(err)
	}
	library := &domain.Library{LibraryCode: "L-" + code, SampleID: sample.ID, AdapterBatchID: adapter.ID}
	if err := svc.CreateLibrary(ctx, library, "library-"+code); err != nil {
		t.Fatal(err)
	}
	if err := svc.AdapterLigation(ctx, library.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	run := &domain.AmplificationRun{RunCode: "R-" + code, TemperatureCurve: `[{"temp":95},{"temp":60}]`}
	if err := svc.AmplificationRun(ctx, library.ID, run, "tester"); err != nil {
		t.Fatal(err)
	}
	if err := svc.PurifyLibrary(ctx, library.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	qc := &domain.QualityCheck{QCResultCode: "Q-" + code, Concentration: 8.5}
	if err := svc.QC(ctx, library.ID, qc, "tester"); err != nil {
		t.Fatal(err)
	}
	pool := &domain.Pool{PoolCode: "P-" + code}
	if err := svc.CreatePool(ctx, pool, "pool-"+code); err != nil {
		t.Fatal(err)
	}
	return library, pool
}

// TestAddLibraryToPoolAtomicRetryAfterTransientWriteFailure reproduces the
// reported scenario: while adding a QC-completed library to a pool, the library
// status write hits a transient database error. The operation must fail without
// leaving any partial persistent result, and retrying the identical request must
// succeed so the pool can be prepared.
func TestAddLibraryToPoolAtomicRetryAfterTransientWriteFailure(t *testing.T) {
	svc, db, _ := setupServiceWithDBPath(t)
	defer db.Close()
	ctx := context.Background()

	library, pool := buildQCCompletedLibrary(t, svc, ctx, "ATM")

	// Inject a flaky library repository that fails exactly one status write.
	// The failure count is shared between the outer (s.repos) and the
	// transaction-scoped repos so the test exercises the write location
	// whichever side of the transaction it lands on.
	var failRemaining int32 = 1
	mkFlaky := func(inner repository.LibraryRepository) *flakyLibraryRepo {
		return &flakyLibraryRepo{LibraryRepository: inner, failRemaining: &failRemaining}
	}
	// Cover the "write leaks outside the transaction" path (the original bug).
	svc.repos.Libraries = mkFlaky(svc.repos.Libraries)
	// Cover the in-transaction path used by the fixed implementation.
	svc.newTxRepos = func(tx *sql.Tx) *repository.Repositories {
		txRepos := sqlite.NewRepositoriesFromTx(tx)
		txRepos.Libraries = mkFlaky(txRepos.Libraries)
		return txRepos
	}

	// First attempt: the library status write fails with a transient error.
	err := svc.AddLibraryToPool(ctx, pool.ID, library.ID, 10, "tester")
	if err == nil {
		t.Fatal("expected first AddLibraryToPool to fail due to transient library status write error")
	}
	if !errors.Is(err, errTransientDB) {
		t.Fatalf("first attempt error = %v, want errTransientDB", err)
	}

	// CRITICAL: a failed attempt must leave no partial persistent result. The
	// pool_recipes insert performed inside the transaction must roll back together
	// with the failed library status write.
	var recipeCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pool_recipes WHERE pool_id=? AND library_id=?`, pool.ID, library.ID).Scan(&recipeCount); err != nil {
		t.Fatal(err)
	}
	if recipeCount != 0 {
		t.Fatalf("partial state left behind: pool_recipes count = %d, want 0 (transaction should roll back atomically)", recipeCount)
	}
	// The library must remain in QC_COMPLETED: its status write did not commit.
	got, err := svc.GetLibrary(ctx, library.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.LibraryQCCompleted {
		t.Fatalf("library status = %s, want QC_COMPLETED (no partial commit)", got.Status)
	}
	if got.PoolID != nil {
		t.Fatalf("library pool_id = %v, want nil (no partial commit)", got.PoolID)
	}

	// Retry the identical request after the transient error cleared. With no
	// partial state left behind, the retry must succeed and move the library
	// into the pool.
	if err := svc.AddLibraryToPool(ctx, pool.ID, library.ID, 10, "tester"); err != nil {
		t.Fatalf("retry after rollback should succeed, got: %v", err)
	}
	got, err = svc.GetLibrary(ctx, library.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.LibraryInPool {
		t.Fatalf("library status = %s, want IN_POOL after retry", got.Status)
	}
	if got.PoolID == nil || *got.PoolID != pool.ID {
		t.Fatalf("library pool_id = %v, want %d", got.PoolID, pool.ID)
	}

	// The pool can now be prepared, which is the end-to-end goal that was
	// previously blocked by the stuck library state.
	if err := svc.PreparePool(ctx, pool.ID, "tester"); err != nil {
		t.Fatalf("PreparePool failed after retry: %v", err)
	}
}

// TestAddLibraryToPoolAtomicAcrossRestart extends the scenario across a service
// restart (close and reopen the same database file), mirroring the reported
// operational sequence: a transient failure, then a restart, then a retry.
func TestAddLibraryToPoolAtomicAcrossRestart(t *testing.T) {
	svc, db, dbPath := setupServiceWithDBPath(t)
	ctx := context.Background()

	library, pool := buildQCCompletedLibrary(t, svc, ctx, "RST")

	var failRemaining int32 = 1
	mkFlaky := func(inner repository.LibraryRepository) *flakyLibraryRepo {
		return &flakyLibraryRepo{LibraryRepository: inner, failRemaining: &failRemaining}
	}
	svc.repos.Libraries = mkFlaky(svc.repos.Libraries)
	svc.newTxRepos = func(tx *sql.Tx) *repository.Repositories {
		txRepos := sqlite.NewRepositoriesFromTx(tx)
		txRepos.Libraries = mkFlaky(txRepos.Libraries)
		return txRepos
	}

	// First attempt fails on the library status write, leaving no partial state.
	if err := svc.AddLibraryToPool(ctx, pool.ID, library.ID, 10, "tester"); !errors.Is(err, errTransientDB) {
		t.Fatalf("first attempt error = %v, want errTransientDB", err)
	}

	// Restart the service against the same database file.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	recovered := NewService(sqlite.NewRepositories(reopened), reopened, nil)

	// Retry with a fresh service: succeeds because the failed attempt left no
	// partial pool_recipes row.
	if err := recovered.AddLibraryToPool(ctx, pool.ID, library.ID, 10, "tester"); err != nil {
		t.Fatalf("retry after restart should succeed, got: %v", err)
	}
	got, err := recovered.GetLibrary(ctx, library.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.LibraryInPool {
		t.Fatalf("library status = %s, want IN_POOL after restart retry", got.Status)
	}
	if err := recovered.PreparePool(ctx, pool.ID, "tester"); err != nil {
		t.Fatalf("PreparePool failed after restart retry: %v", err)
	}
}
