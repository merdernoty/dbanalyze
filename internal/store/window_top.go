package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type WindowTopRow struct {
	QueryID string
	Query   string
	Calls   int64
	TotalMS float64
	MeanMS  float64
}

func WindowTop(ctx context.Context, db *sql.DB, projectName string, window time.Duration, limit int) ([]WindowTopRow, error) {
	var projectID int64
	if err := db.QueryRowContext(ctx, `SELECT id FROM projects WHERE name = ?`, projectName).Scan(&projectID); err != nil {
		return nil, fmt.Errorf("project %q not found in sqlite (run collect first): %w", projectName, err)
	}

	var t2s string
	if err := db.QueryRowContext(ctx, `
		SELECT max(s.captured_at)
		FROM snapshots s
		JOIN fingerprints f ON f.id = s.fingerprint_id
		WHERE f.project_id = ?
	`, projectID).Scan(&t2s); err != nil {
		return nil, err
	}
	if t2s == "" {
		return nil, fmt.Errorf("no snapshots for project %q (run collect)", projectName)
	}

	t2, err := time.Parse(time.RFC3339, t2s)
	if err != nil {
		return nil, fmt.Errorf("invalid captured_at %q: %w", t2s, err)
	}

	cut := t2.Add(-window).UTC().Format(time.RFC3339)
	var t1s string
	if err := db.QueryRowContext(ctx, `
		SELECT max(s.captured_at)
		FROM snapshots s
		JOIN fingerprints f ON f.id = s.fingerprint_id
		WHERE f.project_id = ?
		  AND s.captured_at <= ?
	`, projectID, cut).Scan(&t1s); err != nil {
		return nil, err
	}
	if t1s == "" {
		return nil, fmt.Errorf("not enough history for window %s (need snapshots older than %s)", window, cut)
	}

	rows, err := db.QueryContext(ctx, `
		WITH s2 AS (
			SELECT s.fingerprint_id, s.calls AS calls2, s.total_time_ms AS total2
			FROM snapshots s
			WHERE s.captured_at = ?
		),
		s1 AS (
			SELECT s.fingerprint_id, s.calls AS calls1, s.total_time_ms AS total1
			FROM snapshots s
			WHERE s.captured_at = ?
		)
		SELECT
			f.queryid,
			f.normalized_query,
			(s2.calls2 - COALESCE(s1.calls1, 0)) AS delta_calls,
			(s2.total2 - COALESCE(s1.total1, 0.0)) AS delta_total_ms
		FROM s2
		JOIN fingerprints f ON f.id = s2.fingerprint_id
		LEFT JOIN s1 ON s1.fingerprint_id = s2.fingerprint_id
		WHERE f.project_id = ?
		   AND (s2.total2 - COALESCE(s1.total1, 0.0)) > 0
  		   AND f.normalized_query NOT LIKE '%pg_stat_statements%'
  		   AND f.normalized_query NOT LIKE 'SELECT pg_backend_pid%'
           AND f.normalized_query NOT LIKE 'SELECT $1'
		ORDER BY delta_total_ms DESC
		LIMIT ?
	`, t2.UTC().Format(time.RFC3339), t1s, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]WindowTopRow, 0, limit)
	for rows.Next() {
		var (
			queryID    string
			query      string
			deltaCalls int64
			deltaTotal float64
		)
		if err := rows.Scan(&queryID, &query, &deltaCalls, &deltaTotal); err != nil {
			return nil, err
		}

		mean := 0.0
		if deltaCalls > 0 {
			mean = deltaTotal / float64(deltaCalls)
		}

		out = append(out, WindowTopRow{
			QueryID: queryID,
			Query:   query,
			Calls:   deltaCalls,
			TotalMS: deltaTotal,
			MeanMS:  mean,
		})
	}
	return out, rows.Err()
}
