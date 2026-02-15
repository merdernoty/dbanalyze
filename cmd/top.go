package cmd

import (
	"context"
	"dbanalyze/internal/apppaths"
	"dbanalyze/internal/config"
	"dbanalyze/internal/pg/pgstats"
	"dbanalyze/internal/store"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"
)

var topCmd = &cobra.Command{
	Use:   "top",
	Short: "Show most expensive queries",
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, _ := cmd.Flags().GetInt("limit")
		windowStr, _ := cmd.Flags().GetString("window")

		cfgPath, err := apppaths.ConfigPath()
		if err != nil {
			return err
		}
		cfg, err := config.Load(cfgPath)
		if err != nil {
			return err
		}
		if cfg.ActiveProject == "" {
			return fmt.Errorf("no active project. Run: dbanalyze connect --name <name> --dsn <dsn>")
		}
		dsn, ok := cfg.Projects[cfg.ActiveProject]
		if !ok || dsn == "" {
			return fmt.Errorf("active project %q has no DSN in config", cfg.ActiveProject)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if windowStr != "" && windowStr != "0" {
			win, err := time.ParseDuration(windowStr)
			if err != nil {
				return fmt.Errorf("invalid --window %q: %w", windowStr, err)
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

			rows, err := store.WindowTop(ctx, sqliteDB, cfg.ActiveProject, win, limit)
			if err != nil {
				return err
			}

			w := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
			fmt.Fprintf(w, "RANK\tTOTAL_MS\tMEAN_MS\tCALLS\tQUERYID\tQUERY\n")

			for i, r := range rows {
				q := strings.ReplaceAll(r.Query, "\n", " ")
				q = strings.ReplaceAll(q, "\r", " ")
				q = strings.ReplaceAll(q, "\t", " ")
				q = strings.Join(strings.Fields(q), " ")

				maxLen := 120
				if len(q) > maxLen {
					q = q[:maxLen] + "…"
				}

				fmt.Fprintf(w, "%d\t%.2f\t%.2f\t%d\t%s\t%s\n",
					i+1, r.TotalMS, r.MeanMS, r.Calls, r.QueryID, q)
			}
			_ = w.Flush()

			return nil
		}

		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			return err
		}
		defer pool.Close()

		rows, err := pgstats.TopQueries(ctx, pool, limit)
		if err != nil {
			return err
		}

		w := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
		fmt.Fprintf(w, "RANK\tTOTAL_MS\tMEAN_MS\tCALLS\tROWS\tQUERYID\tQUERY\n")
		for i, r := range rows {
			q := strings.ReplaceAll(r.Query, "\n", " ")
			q = strings.ReplaceAll(q, "\r", " ")
			q = strings.ReplaceAll(q, "\t", " ")
			q = strings.Join(strings.Fields(q), " ")

			maxLen := 120
			if len(q) > maxLen {
				q = q[:maxLen] + "…"
			}
			fmt.Fprintf(w, "%d\t%.2f\t%.2f\t%d\t%d\t%s\t%s\n",
				i+1, r.TotalMS, r.MeanMS, r.Calls, r.Rows, r.QueryID, q)
		}
		_ = w.Flush()

		return nil
	},
}

func init() {
	topCmd.Flags().Int("limit", 20, "How many queries to show")
	topCmd.Flags().String("window", "24h", "Time window based on local snapshots. Use 0 for live mode (pg_stat_statements)")
	rootCmd.AddCommand(topCmd)
}
