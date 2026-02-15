package cmd

import (
	"database/sql"
	"dbanalyze/internal/apppaths"
	"dbanalyze/internal/config"
	"dbanalyze/internal/store"
	"fmt"
	"io/ioutil"
	"os"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a db and client",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := apppaths.Dir()
		if err != nil {
			return err
		}

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}

		cfgPath, err := apppaths.ConfigPath()
		if err != nil {
			return err
		}
		if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
			data, err := config.Marshal(config.Default())
			if err != nil {
				return err
			}
			if err := ioutil.WriteFile(cfgPath, data, 0o600); err != nil {
				return err
			}
		}
		dbPath, err := apppaths.DBPath()
		if err != nil {
			return err
		}
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			return err
		}
		defer db.Close()

		if err := store.InitSchema(db); err != nil {
			return err
		}

		fmt.Println("initialized db")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
