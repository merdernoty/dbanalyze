package store

import (
	"context"
	"database/sql"
	"time"
)

type FingerprintUpsert struct {
	ProjectID       int64
	QueryID         string
	NormalizedQuery string
}

type SnapshotInsert struct {
	FingerprintID int64
	CapturedAt    time.Time
	Calls         int64
	TotalMS       float64
	MeanMS        float64
}

func EnsureProject(ctx context.Context, db *sql.DB, name string) (int64, error) {
	var id int64
	err := db.QueryRowContext(ctx, `SELECT id FROM projects WHERE name = ?`, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}

	res, err := db.ExecContext(ctx, `INSERT INTO projects(name) VALUES (?)`, name)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func UpsertFingerprint(ctx context.Context, tx *sql.Tx, in FingerprintUpsert) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `
		INSERT INTO fingerprints (project_id, queryid, normalized_query, first_seen, last_seen)
		VALUES (?, ?, ?, datetime('now'), datetime('now'))
		ON CONFLICT(project_id, queryid)
		DO UPDATE SET
			normalized_query=excluded.normalized_query,
			last_seen=datetime('now')
		RETURNING id
	`, in.ProjectID, in.QueryID, in.NormalizedQuery).Scan(&id)
	return id, err
}

func InsertSnapshot(ctx context.Context, tx *sql.Tx, in SnapshotInsert) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO snapshots (fingerprint_id, captured_at, calls, total_time_ms, mean_time_ms)
		VALUES (?, ?, ?, ?, ?)
	`, in.FingerprintID, in.CapturedAt.UTC().Format(time.RFC3339), in.Calls, in.TotalMS, in.MeanMS)
	return err
}
