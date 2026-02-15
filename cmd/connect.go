package cmd

import (
	"context"
	"dbanalyze/internal/apppaths"
	"dbanalyze/internal/config"
	"dbanalyze/internal/pg/pgcheck"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

var connectCmd = &cobra.Command{
	Use:   "connect",
	Short: "Save a Postgres DSN under a project name and run sanity checks",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName, _ := cmd.Flags().GetString("name")
		dsn, _ := cmd.Flags().GetString("dsn")

		if dsn == "" {
			return fmt.Errorf("--dsn is required")
		}

		if projectName == "" {
			projectName = "default"
		}

		cfgPath, err := apppaths.ConfigPath()
		if err != nil {
			return err
		}

		if _, err := os.Stat(cfgPath); err != nil {
			return fmt.Errorf("dbanalyze is not initialized. Run `dbanalyze init` first: %w", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := pgcheck.SanityCheck(ctx, dsn); err != nil {
			return err
		}

		cfg, err := config.Load(cfgPath)
		if err != nil {
			return err
		}

		cfg.Projects[projectName] = dsn
		cfg.ActiveProject = projectName

		if err := config.Save(cfgPath, cfg); err != nil {
			return err
		}

		fmt.Printf("connected: project=%s (active)\n", projectName)
		return nil
	},
}

func init() {
	connectCmd.Flags().String("name", "default", "Project alias name")
	connectCmd.Flags().String("dsn", "", "Postgres DSN (postgres://...)")
	_ = connectCmd.MarkFlagRequired("dsn")

	rootCmd.AddCommand(connectCmd)
}
