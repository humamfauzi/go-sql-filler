package cmd

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/humamfauzi/go-sql-filler/internal/errors"
	"github.com/spf13/cobra"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

var (
	fillDSN           string
	fillConfig        string
	fillConfigFile    string
	fillTransaction   bool
	fillPurge         bool
	fillBatchSize     int
	fillUniqueRetries int
	fillVerbose       bool
	fillNoProgress    bool
)

var fillCmd = &cobra.Command{
	Use:   "fill",
	Short: "Fill database with test data",
	Long: `Fills a database with realistic test data based on generated schema files.
The schema files must be generated first using the 'generate' command.

Examples:
  # Fill database using generated schema directory
  go-sql-filler fill --config ./schema/localhost_mydb --dsn "postgres://user:pass@localhost/mydb"
  
  # Fill with transaction and purge existing data
  go-sql-filler fill --config ./schema/localhost_mydb --dsn "postgres://..." --transaction --purge
  
  # Fill using a config file (for multiple databases)
  go-sql-filler fill --config-file filler-config.yaml`,
	RunE: runFill,
}

func init() {
	rootCmd.AddCommand(fillCmd)

	fillCmd.Flags().StringVar(&fillDSN, "dsn", "", "Database connection string")
	fillCmd.Flags().StringVar(&fillConfig, "config", "", "Path to generated schema directory")
	fillCmd.Flags().StringVar(&fillConfigFile, "config-file", "", "Path to YAML configuration file")
	fillCmd.Flags().BoolVar(&fillTransaction, "transaction", false, "Use database transaction")
	fillCmd.Flags().BoolVar(&fillPurge, "purge", false, "Truncate tables before filling")
	fillCmd.Flags().IntVar(&fillBatchSize, "batch-size", 500, "Number of rows per batch")
	fillCmd.Flags().IntVar(&fillUniqueRetries, "unique-retries", 5, "Number of retries for unique constraint violations")
	fillCmd.Flags().BoolVar(&fillVerbose, "verbose", false, "Enable verbose output")
	fillCmd.Flags().BoolVar(&fillNoProgress, "no-progress", false, "Disable progress bars")

	// Either config or config-file is required
	fillCmd.MarkFlagsOneRequired("config", "config-file")
}

func runFill(cmd *cobra.Command, args []string) error {
	fmt.Println("🚧 The 'fill' command is not yet implemented.")
	fmt.Println()
	fmt.Println("The fill command requires dynamic loading of generated Go files,")
	fmt.Println("which is a complex feature that needs additional implementation.")
	fmt.Println()
	fmt.Println("Current workaround:")
	fmt.Println("  1. Navigate to your generated schema directory")
	fmt.Println("  2. Import the table generators in your own Go program")
	fmt.Println("  3. Use the filler.Filler to fill your database")
	fmt.Println()
	fmt.Println("Example code:")
	fmt.Println("  import (")
	fmt.Println("    \"github.com/humamfauzi/go-sql-filler/internal/filler\"")
	fmt.Println("    schema \"path/to/generated/schema\"")
	fmt.Println("  )")
	fmt.Println()
	fmt.Println("  db, _ := sql.Open(\"postgres\", dsn)")
	fmt.Println("  f := filler.NewFiller(db, filler.Config{")
	fmt.Println("    Transaction: true,")
	fmt.Println("    Purge: true,")
	fmt.Println("    BatchSize: 500,")
	fmt.Println("  })")
	fmt.Println("  generators := schema.TableGenerators()")
	fmt.Println("  f.Fill(context.Background(), generators)")

	return errors.NewValidationError("fill command not yet implemented", nil)
}

func runFillImpl(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Validate configuration
	validator := errors.NewValidator()

	if fillConfig != "" {
		if err := validator.ValidateSchemaPath(fillConfig); err != nil {
			errors.PrintError(err)
			return err
		}
	}

	if fillConfigFile != "" {
		if err := validator.ValidateConfigFile(fillConfigFile); err != nil {
			errors.PrintError(err)
			return err
		}
	}

	if fillDSN != "" {
		dbType, _, err := parseDSN(fillDSN)
		if err != nil {
			errors.PrintError(err)
			return err
		}

		if err := validator.ValidateDSN(fillDSN, dbType); err != nil {
			errors.PrintError(err)
			return err
		}
	}

	// Validate batch size and retries
	if err := validator.ValidateBatchSize(fillBatchSize); err != nil {
		errors.PrintError(err)
		return err
	}

	if err := validator.ValidateUniqueRetries(fillUniqueRetries); err != nil {
		errors.PrintError(err)
		return err
	}

	// TODO: Implement dynamic schema loading
	// This is the challenging part - we need to:
	// 1. Load the generated Go files from fillConfig directory
	// 2. Compile them (or use go/plugin)
	// 3. Extract the TableGenerators() function
	// 4. Call the filler with those generators

	fmt.Println("🚧 Dynamic schema loading not yet implemented")

	// For now, just connect to the database to verify it works
	if fillDSN != "" {
		dbType, _, _ := parseDSN(fillDSN)
		db, err := sql.Open(dbType, convertDSN(fillDSN, dbType))
		if err != nil {
			err = errors.NewConnectionError("failed to connect to database", err)
			errors.PrintError(err)
			return err
		}
		defer db.Close()

		if err := db.Ping(); err != nil {
			err = errors.NewConnectionError("failed to ping database", err)
			errors.PrintError(err)
			return err
		}

		fmt.Printf("✓ Successfully connected to %s database\n", dbType)
	}

	_ = ctx
	return nil
}
