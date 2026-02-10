/*
Copyright 2026 Karthik Nayak
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "db-compare",
	Short: "Compare data between database tables",
	Long: `db-compare is a CLI tool for comparing data between database tables.

It supports comparing tables without primary keys by aggregating numeric columns
and grouping by string/categorical columns, then comparing the aggregated results.

Currently supports:
  - BigQuery (bqCompare command)

Future database support planned:
  - Snowflake
  - PostgreSQL`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
}
