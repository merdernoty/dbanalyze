package store

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

func Open(dbPath string) (*sql.DB, error) {
	return sql.Open("sqlite", dbPath)
}

func InitSchema(db *sql.DB) error {
	stmts := []string{
		`PRAGMA journal_mode = WAL;`,
		`PRAGMA foreign_keys = ON;`,

		`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY);`,

		`CREATE TABLE IF NOT EXISTS projects (
    		id INTEGER PRIMARY KEY AUTOINCREMENT,
    		name TEXT NOT NULL UNIQUE,
    		created_at TEXT NOT NULL DEFAULT (datetime('now'))
		);`,
		`CREATE TABLE IF NOT EXISTS fingerprints (
    		id INTEGER PRIMARY KEY AUTOINCREMENT,
    		project_id INTEGER NOT NULL,
    		queryid TEXT NOT NULL,
    		normalized_query TEXT NOT NULL,
    		first_seen TEXT NOT NULL DEFAULT (datetime('now')),
    		last_seen TEXT NOT NULL DEFAULT (datetime('now')),
    		UNIQUE(project_id, queryid)
		);`,
		`CREATE TABLE IF NOT EXISTS snapshots (
   			id INTEGER PRIMARY KEY AUTOINCREMENT,
   			fingerprint_id INTEGER NOT NULL,
   			captured_at TEXT NOT NULL DEFAULT (datetime('now')),
    		calls INTEGER NOT NULL,
    		total_time_ms REAL NOT NULL,
    		mean_time_ms REAL NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS recommendations (
    		id INTEGER PRIMARY KEY AUTOINCREMENT,
    		fingerprint_id INTEGER NOT NULL,
    		created_at TEXT NOT NULL DEFAULT (datetime('now')),
    		ddl TEXT NOT NULL,
    		rollback_ddl TEXT,
    		expected_gain_ms_per_day REAL,
    		risk_score REAL NOT NULL,
    		status TEXT NOT NULL DEFAULT 'new'
		);`,
		`CREATE INDEX IF NOT EXISTS idx_snapshots_fp_time
ON snapshots(fingerprint_id, captured_at);`,
	}

	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
