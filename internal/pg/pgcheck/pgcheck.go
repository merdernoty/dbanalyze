package pgcheck

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func SanityCheck(ctx context.Context, dsn string) error {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	var ok bool
	err = pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'pg_stat_statements');`,
	).Scan(&ok)
	if err != nil {
		return fmt.Errorf("failed to check pg_stat_statements: %w", err)
	}
	if !ok {
		return fmt.Errorf("pg_stat_statements is not installed (CREATE EXTENSION pg_stat_statements; and ensure shared_preload_libraries includes it)")
	}
	return nil
}
