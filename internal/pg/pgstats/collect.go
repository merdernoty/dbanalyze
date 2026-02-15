package pgstats

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StatRow struct {
	QueryID string
	Query   string
	Calls   int64
	TotalMS float64
	MeanMS  float64
	Rows    int64
}

func ReadStats(ctx context.Context, pool *pgxpool.Pool, limit int) ([]StatRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT queryid::text, query, calls, total_exec_time, mean_exec_time, rows
		FROM pg_stat_statements
		ORDER BY total_exec_time DESC
		LIMIT $1
	`, limit)
	if err == nil {
		defer rows.Close()
		return scanStats(rows)
	}

	rows2, err2 := pool.Query(ctx, `
		SELECT queryid::text, query, calls, total_time, mean_time, rows
		FROM pg_stat_statements
		ORDER BY total_time DESC
		LIMIT $1
	`, limit)
	if err2 != nil {
		return nil, fmt.Errorf("pg_stat_statements query failed: new=%v old=%v", err, err2)
	}
	defer rows2.Close()
	return scanStats(rows2)
}

func scanStats(rows pgx.Rows) ([]StatRow, error) {
	out := make([]StatRow, 0, 256)
	for rows.Next() {
		var r StatRow
		if err := rows.Scan(&r.QueryID, &r.Query, &r.Calls, &r.TotalMS, &r.MeanMS, &r.Rows); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
