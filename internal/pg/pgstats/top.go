package pgstats

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TopQueryRow struct {
	QueryID string
	Query   string
	Calls   int64
	TotalMS float64
	MeanMS  float64
	Rows    int64
}

func TopQueries(ctx context.Context, pool *pgxpool.Pool, limit int) ([]TopQueryRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT queryid::text, query, calls, total_exec_time, mean_exec_time, rows
		FROM pg_stat_statements
		WHERE query NOT ILIKE '%pg_stat_statements%'
  			AND query NOT ILIKE 'SELECT pg_backend_pid%'
  			AND query NOT ILIKE 'SELECT $1'
		ORDER BY total_exec_time DESC
		LIMIT $1
	`, limit)
	if err == nil {
		defer rows.Close()
		return scanTop(rows)
	}

	rows2, err2 := pool.Query(ctx, `
		SELECT queryid::text, query, calls, total_time, mean_time, rows
		FROM pg_stat_statements
		WHERE query NOT ILIKE '%pg_stat_statements%'
  			AND query NOT ILIKE 'SELECT pg_backend_pid%'
			AND query NOT ILIKE 'SELECT $1'
		ORDER BY total_time DESC
		LIMIT $1
	`, limit)
	if err2 != nil {
		return nil, fmt.Errorf("pg_stat_statements query failed: new=%v old=%v", err, err2)
	}
	defer rows2.Close()

	return scanTop(rows2)
}

func scanTop(rows pgx.Rows) ([]TopQueryRow, error) {
	result := make([]TopQueryRow, 0, 32)

	for rows.Next() {
		var r TopQueryRow

		err := rows.Scan(
			&r.QueryID,
			&r.Query,
			&r.Calls,
			&r.TotalMS,
			&r.MeanMS,
			&r.Rows,
		)
		if err != nil {
			return nil, err
		}

		result = append(result, r)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
