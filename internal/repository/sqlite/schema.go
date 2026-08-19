package sqlite

import (
	"database/sql"
	"fmt"
)

func Migrate(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS samples (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			sample_code TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'DRAFT',
			version INTEGER NOT NULL DEFAULT 1,
			degradation TEXT NOT NULL DEFAULT '',
			extraction_batch TEXT NOT NULL DEFAULT '',
			well_position TEXT NOT NULL DEFAULT '',
			normalization_plan TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS libraries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			library_code TEXT NOT NULL UNIQUE,
			sample_id INTEGER NOT NULL REFERENCES samples(id),
			adapter_batch_id INTEGER NOT NULL REFERENCES adapter_batches(id),
			status TEXT NOT NULL DEFAULT 'DRAFT',
			version INTEGER NOT NULL DEFAULT 1,
			concentration REAL NOT NULL DEFAULT 0,
			pool_id INTEGER REFERENCES pools(id),
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS adapter_batches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_code TEXT NOT NULL UNIQUE,
			adapter_type TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'AVAILABLE',
			version INTEGER NOT NULL DEFAULT 1,
			total_count INTEGER NOT NULL DEFAULT 0,
			used_count INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS amplification_runs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			run_code TEXT NOT NULL UNIQUE,
			library_id INTEGER NOT NULL REFERENCES libraries(id),
			status TEXT NOT NULL DEFAULT 'DRAFT',
			version INTEGER NOT NULL DEFAULT 1,
			temperature_curve TEXT NOT NULL DEFAULT '',
			validated_curve INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS quality_checks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			qc_result_code TEXT NOT NULL UNIQUE,
			library_id INTEGER NOT NULL REFERENCES libraries(id),
			concentration REAL NOT NULL,
			status TEXT NOT NULL DEFAULT 'PENDING',
			version INTEGER NOT NULL DEFAULT 1,
			review_comment TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS pools (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			pool_code TEXT NOT NULL UNIQUE,
			status TEXT NOT NULL DEFAULT 'DRAFT',
			version INTEGER NOT NULL DEFAULT 1,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS pool_recipes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			pool_id INTEGER NOT NULL REFERENCES pools(id),
			library_id INTEGER NOT NULL REFERENCES libraries(id),
			volume REAL NOT NULL,
			UNIQUE(pool_id, library_id)
		)`,
		`CREATE TABLE IF NOT EXISTS audit_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			object_type TEXT NOT NULL,
			object_id INTEGER NOT NULL,
			action TEXT NOT NULL,
			operator TEXT NOT NULL,
			context TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS idempotency_keys (
			key TEXT PRIMARY KEY,
			created_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS background_tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_type TEXT NOT NULL,
			object_type TEXT NOT NULL,
			object_id INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'PENDING',
			retries INTEGER NOT NULL DEFAULT 0,
			max_retries INTEGER NOT NULL DEFAULT 5,
			next_run_at TIMESTAMP NOT NULL,
			last_error TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS extraction_batches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_code TEXT NOT NULL UNIQUE,
			sample_id INTEGER NOT NULL REFERENCES samples(id),
			extraction_date TIMESTAMP NOT NULL,
			created_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS well_positions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			sample_id INTEGER NOT NULL REFERENCES samples(id),
			plate_id TEXT NOT NULL,
			row TEXT NOT NULL,
			col INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS normalization_plans (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			sample_id INTEGER NOT NULL REFERENCES samples(id),
			target_conc REAL NOT NULL,
			volume REAL NOT NULL,
			diluent TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS failure_redo_tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			object_type TEXT NOT NULL,
			object_id INTEGER NOT NULL,
			reason TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'PENDING',
			retries INTEGER NOT NULL DEFAULT 0,
			next_run_at TIMESTAMP NOT NULL,
			last_error TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS sequencing_handoffs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			pool_id INTEGER NOT NULL REFERENCES pools(id),
			operator TEXT NOT NULL,
			handoff_time TIMESTAMP NOT NULL,
			comment TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS rule_versions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			rule_code TEXT NOT NULL,
			version INTEGER NOT NULL,
			description TEXT NOT NULL,
			active INTEGER NOT NULL DEFAULT 1,
			created_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS execution_batches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_type TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'PENDING',
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS exception_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			object_type TEXT NOT NULL,
			object_id INTEGER NOT NULL,
			exception_type TEXT NOT NULL,
			description TEXT NOT NULL,
			occurred_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS review_tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			object_type TEXT NOT NULL,
			object_id INTEGER NOT NULL,
			assigned_to TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'PENDING',
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_samples_status ON samples(status)`,
		`CREATE INDEX IF NOT EXISTS idx_libraries_status ON libraries(status)`,
		`CREATE INDEX IF NOT EXISTS idx_libraries_pool ON libraries(pool_id)`,
		`CREATE INDEX IF NOT EXISTS idx_runs_library ON amplification_runs(library_id)`,
		`CREATE INDEX IF NOT EXISTS idx_qc_library ON quality_checks(library_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_object ON audit_records(object_type, object_id)`,
		`CREATE INDEX IF NOT EXISTS idx_bgtasks_next_run ON background_tasks(next_run_at)`,
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}
