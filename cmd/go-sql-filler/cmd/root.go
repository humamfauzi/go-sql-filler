package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "go-sql-filler",
	Short: "Generate and fill databases with realistic test data",
	Long: `go-sql-filler is a command-line tool that introspects database schemas,
generates Go code representing table structures, and fills tables with 
realistic test data while respecting constraints and relationships.

It supports PostgreSQL and MySQL databases.`,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Global flags can be added here if needed
}
