package http_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	httpapi "github.com/example/seqflow/internal/http"
	"github.com/example/seqflow/internal/repository/sqlite"
	"github.com/example/seqflow/internal/service"
)

func setupHandler(t *testing.T) http.Handler {
	t.Helper()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "http.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.Migrate(db); err != nil {
		t.Fatal(err)
	}
	return httpapi.NewHandler(service.NewService(sqlite.NewRepositories(db), db, nil), nil)
}

func TestHealthz(t *testing.T) {
	handler := setupHandler(t)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestCreateAndGetSampleAPI(t *testing.T) {
	handler := setupHandler(t)
	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/api/v1/samples", bytes.NewBufferString(`{"sample_code":"S-HTTP","name":"api","degradation":"low"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d: %s", create.Code, create.Body.String())
	}
	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/api/v1/samples/1", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("get status = %d: %s", get.Code, get.Body.String())
	}
	if !strings.Contains(get.Body.String(), `"sample_code":"S-HTTP"`) {
		t.Fatalf("unexpected body: %s", get.Body.String())
	}
}

func TestMissingResourceMapsToNotFound(t *testing.T) {
	handler := setupHandler(t)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/samples/999", nil))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d: %s", rr.Code, rr.Body.String())
	}
}
