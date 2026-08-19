package service_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository/sqlite"
	"github.com/example/seqflow/internal/service"
)

func setupService(t *testing.T) (*service.Service, *sql.DB, string) {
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
	return service.NewService(sqlite.NewRepositories(db), db, nil), db, dbPath
}

func TestFullBusinessChainAndSequencingHandoff(t *testing.T) {
	svc, db, _ := setupService(t)
	defer db.Close()
	ctx := context.Background()
	adapter := &domain.AdapterBatch{BatchCode: "A-001", AdapterType: "dual", TotalCount: 24}
	if err := svc.CreateAdapter(ctx, adapter, "adapter-1"); err != nil {
		t.Fatal(err)
	}
	sample := &domain.Sample{SampleCode: "S-001", Name: "sample", Degradation: "low"}
	if err := svc.CreateSample(ctx, sample, "sample-1"); err != nil {
		t.Fatal(err)
	}
	library := &domain.Library{LibraryCode: "L-001", SampleID: sample.ID, AdapterBatchID: adapter.ID}
	if err := svc.CreateLibrary(ctx, library, "library-1"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AdapterLigation(ctx, library.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	run := &domain.AmplificationRun{RunCode: "R-001", TemperatureCurve: `[{"temp":95},{"temp":60}]`}
	if err := svc.AmplificationRun(ctx, library.ID, run, "tester"); err != nil {
		t.Fatal(err)
	}
	if err := svc.PurifyLibrary(ctx, library.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	qc := &domain.QualityCheck{QCResultCode: "Q-001", Concentration: 8.5}
	if err := svc.QC(ctx, library.ID, qc, "tester"); err != nil {
		t.Fatal(err)
	}
	pool := &domain.Pool{PoolCode: "P-001"}
	if err := svc.CreatePool(ctx, pool, "pool-1"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AddLibraryToPool(ctx, pool.ID, library.ID, 10, "tester"); err != nil {
		t.Fatal(err)
	}
	if err := svc.PreparePool(ctx, pool.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	handoff := &domain.SequencingHandoff{Operator: "tester", Comment: "ready"}
	if err := svc.RegisterSequencing(ctx, pool.ID, handoff, "tester"); err != nil {
		t.Fatal(err)
	}
	if handoff.ID == 0 {
		t.Fatal("sequencing handoff ID was not populated")
	}
	got, err := svc.GetPool(ctx, pool.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "SEQUENCING" {
		t.Fatalf("pool status = %s, want SEQUENCING", got.Status)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sequencing_handoffs WHERE pool_id = ?`, pool.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("handoff count = %d, want 1", count)
	}
}

func TestTransactionRollbackAtomicAllowsRetry(t *testing.T) {
	svc, db, _ := setupService(t)
	defer db.Close()
	ctx := context.Background()
	sample := &domain.Sample{SampleCode: "S-RB", Name: "rollback", Degradation: "low"}
	if err := svc.CreateSample(ctx, sample, "sample-rb"); err != nil {
		t.Fatal(err)
	}
	bad := &domain.Library{LibraryCode: "L-RB", SampleID: sample.ID, AdapterBatchID: 999999}
	if err := svc.CreateLibrary(ctx, bad, "retry-key"); err == nil {
		t.Fatal("expected foreign-key failure")
	}
	adapter := &domain.AdapterBatch{BatchCode: "A-RB", AdapterType: "dual", TotalCount: 8}
	if err := svc.CreateAdapter(ctx, adapter, "adapter-rb"); err != nil {
		t.Fatal(err)
	}
	good := &domain.Library{LibraryCode: "L-RB", SampleID: sample.ID, AdapterBatchID: adapter.ID}
	if err := svc.CreateLibrary(ctx, good, "retry-key"); err != nil {
		t.Fatalf("retry after rollback failed: %v", err)
	}
	var keys int
	if err := db.QueryRow(`SELECT COUNT(*) FROM idempotency_keys WHERE key = ?`, "library:create:retry-key").Scan(&keys); err != nil {
		t.Fatal(err)
	}
	if keys != 1 {
		t.Fatalf("idempotency key count = %d, want 1", keys)
	}
}

func TestRestartRecoveryPersistence(t *testing.T) {
	svc, db, dbPath := setupService(t)
	ctx := context.Background()
	sample := &domain.Sample{SampleCode: "S-RESTART", Name: "restart", Degradation: "medium"}
	if err := svc.CreateSample(ctx, sample, "restart-1"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	recovered := service.NewService(sqlite.NewRepositories(reopened), reopened, nil)
	got, err := recovered.GetSample(ctx, sample.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.SampleCode != sample.SampleCode || got.Degradation != sample.Degradation {
		t.Fatalf("recovered sample = %#v", got)
	}
}
