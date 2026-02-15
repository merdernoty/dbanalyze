package cmd

import (
	"context"
	"database/sql"
	"dbanalyze/internal/pg/pgstats"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"

	"dbanalyze/internal/apppaths"
	"dbanalyze/internal/config"
	"dbanalyze/internal/store"
)

var collectCmd = &cobra.Command{
	Use:   "collect",
	Short: "Collect pg_stat_statements snapshot into local SQLite",
	RunE: func(cmd *cobra.Command, args []string) error {
		once, _ := cmd.Flags().GetBool("once")
		interval, _ := cmd.Flags().GetDuration("interval")
		limit, _ := cmd.Flags().GetInt("limit")

		cfgPath, err := apppaths.ConfigPath()
		if err != nil {
			return err
		}
		cfg, err := config.Load(cfgPath)
		if err != nil {
			return err
		}
		if cfg.ActiveProject == "" {
			return fmt.Errorf("no active project. Run connect first")
		}
		dsn := cfg.Projects[cfg.ActiveProject]
		if dsn == "" {
			return fmt.Errorf("active project %q has empty DSN", cfg.ActiveProject)
		}

		dbPath, err := apppaths.DBPath()
		if err != nil {
			return err
		}
		sqliteDB, err := store.Open(dbPath)
		if err != nil {
			return err
		}
		defer sqliteDB.Close()

		runOnce := func() error {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			projectID, err := store.EnsureProject(ctx, sqliteDB, cfg.ActiveProject)
			if err != nil {
				return err
			}

			pool, err := pgxpool.New(ctx, dsn)
			if err != nil {
				return err
			}
			defer pool.Close()

			stats, err := pgstats.ReadStats(ctx, pool, limit)
			if err != nil {
				return err
			}

			tx, err := sqliteDB.BeginTx(ctx, &sql.TxOptions{})
			if err != nil {
				return err
			}
			defer func() { _ = tx.Rollback() }()

			now := time.Now().UTC()
			for _, s := range stats {
				fpID, err := store.UpsertFingerprint(ctx, tx, store.FingerprintUpsert{
					ProjectID:       projectID,
					QueryID:         s.QueryID,
					NormalizedQuery: s.Query,
				})
				if err != nil {
					return err
				}
				if err := store.InsertSnapshot(ctx, tx, store.SnapshotInsert{
					FingerprintID: fpID,
					CapturedAt:    now,
					Calls:         s.Calls,
					TotalMS:       s.TotalMS,
					MeanMS:        s.MeanMS,
				}); err != nil {
					return err
				}
			}

			if err := tx.Commit(); err != nil {
				return err
			}

			fmt.Printf("collected: %d statements at %s\n", len(stats), now.Format(time.RFC3339))
			return nil
		}

		if once {
			return runOnce()
		}

		if err := runOnce(); err != nil {
			return err
		}

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			if err := runOnce(); err != nil {
				return err
			}
		}

		return nil
	},
}

func init() {
	collectCmd.Flags().Bool("once", false, "Collect a single snapshot and exit")
	collectCmd.Flags().Duration("interval", 10*time.Minute, "Snapshot interval (daemon mode)")
	collectCmd.Flags().Int("limit", 1000, "How many statements to store per snapshot")
	rootCmd.AddCommand(collectCmd)
}
