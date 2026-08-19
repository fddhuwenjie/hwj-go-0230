package sqlite_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/repository/sqlite"
)

func TestSampleRepoCRUDAndPersistence(t *testing.T) {
	dbPath := "repo_test.db"
	os.Remove(dbPath)
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := sqlite.Migrate(db); err != nil {
		t.Fatal(err)
	}
	repo := sqlite.NewSampleRepo(db)
	ctx := context.Background()
	// 测试创建和读取
	s := &domain.Sample{SampleCode: "RS1", Name: "repo sample", Degradation: "high", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), Status: domain.SampleDraft, Version: 1}
	if err := repo.Create(ctx, s); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetByID(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.SampleCode != "RS1" {
		t.Fatalf("expected RS1, got %s", got.SampleCode)
	}
	// 关闭数据库并重新打开
	db.Close()
	db, err = sqlite.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo = sqlite.NewSampleRepo(db)
	got, err = repo.GetByID(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.SampleCode != "RS1" {
		t.Fatal("persistence failed after reopen")
	}
	os.Remove(dbPath)
}
