package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/humamfauzi/go-sql-filler/internal/codegen"
	"github.com/humamfauzi/go-sql-filler/internal/errors"
	"github.com/humamfauzi/go-sql-filler/internal/introspect"
	"github.com/spf13/cobra"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

var (
	generateDSN           string
	generateOutput        string
	generateTables        []string
	generateExcludeTables []string
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Introspect database schema and generate Go code",
	Long: `Connects to a database, introspects its schema (tables, columns, constraints),
and generates Go code files that can be used to fill the database with test data.

The generated files will be placed in: {output}/{host}_{database}/

Example:
  go-sql-filler generate --dsn "postgres://user:pass@localhost/mydb" --output ./schema
  go-sql-filler generate --dsn "mysql://root:pass@localhost:3306/mydb" --tables users,orders`,
	RunE: runGenerate,
}

func init() {
	rootCmd.AddCommand(generateCmd)

	generateCmd.Flags().StringVar(&generateDSN, "dsn", "", "Database connection string (required)")
	generateCmd.Flags().StringVar(&generateOutput, "output", "./schema", "Output directory for generated files")
	generateCmd.Flags().StringSliceVar(&generateTables, "tables", nil, "Specific tables to generate (comma-separated)")
	generateCmd.Flags().StringSliceVar(&generateExcludeTables, "exclude-tables", nil, "Tables to exclude (comma-separated)")

	generateCmd.MarkFlagRequired("dsn")
}

func runGenerate(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Determine database type and extract database name
	dbType, databaseName, err := parseDSN(generateDSN)
	if err != nil {
		errors.PrintError(err)
		return err
	}

	// Validate DSN
	validator := errors.NewValidator()
	if err := validator.ValidateDSN(generateDSN, dbType); err != nil {
		errors.PrintError(err)
		return err
	}

	// Connect to database
	fmt.Printf("Connecting to %s database...\n", dbType)
	db, err := sql.Open(dbType, convertDSN(generateDSN, dbType))
	if err != nil {
		err = errors.NewConnectionError("failed to open database connection", err)
		errors.PrintError(err)
		return err
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		err = errors.NewConnectionError("failed to ping database", err)
		errors.PrintError(err)
		return err
	}

	// Introspect schema
	fmt.Println("Introspecting database schema...")
	var introspector introspect.Introspector
	if dbType == "postgres" {
		introspector = introspect.NewPostgresIntrospector()
	} else {
		introspector = introspect.NewMySQLIntrospector()
	}

	schema, err := introspector.IntrospectSchema(ctx, db, databaseName)
	if err != nil {
		err = errors.NewSchemaError("failed to introspect schema", err)
		errors.PrintError(err)
		return err
	}

	// Set host info (simplified for now)
	schema.Host = "localhost"
	schema.Port = 5432

	// Filter tables if specified
	if len(generateTables) > 0 || len(generateExcludeTables) > 0 {
		schema.Tables = filterTables(schema.Tables, generateTables, generateExcludeTables)
	}

	if len(schema.Tables) == 0 {
		err = errors.NewValidationError("no tables found to generate", nil)
		errors.PrintError(err)
		return err
	}

	fmt.Printf("Found %d tables to generate\n", len(schema.Tables))

	// Generate code
	fmt.Println("Generating Go code...")
	generator := codegen.NewGenerator(schema, generateOutput)
	if err := generator.Generate(); err != nil {
		err = errors.NewFileSystemError("failed to generate code", err)
		errors.PrintError(err)
		return err
	}

	// Get output path
	pkgName := sanitizePackageName(fmt.Sprintf("%s_%s", schema.Host, schema.DatabaseName))
	outputPath := filepath.Join(generateOutput, pkgName)

	// Generate loader file
	if err := generateLoader(outputPath, schema); err != nil {
		err = errors.NewFileSystemError("failed to generate loader", err)
		errors.PrintError(err)
		return err
	}

	fmt.Printf("\n✓ Successfully generated code at: %s\n", outputPath)
	fmt.Printf("\nTo fill the database, run:\n")
	fmt.Printf("  go-sql-filler fill --config %s --dsn \"%s\"\n", outputPath, generateDSN)

	return nil
}

func parseDSN(dsn string) (dbType string, databaseName string, err error) {
	// Determine database type
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		dbType = "postgres"
		// Parse URL to extract database name
		u, parseErr := url.Parse(dsn)
		if parseErr != nil {
			err = errors.NewValidationError("invalid DSN format", parseErr)
			return
		}
		databaseName = strings.TrimPrefix(u.Path, "/")
	} else if strings.HasPrefix(dsn, "mysql://") {
		dbType = "mysql"
		// Parse MySQL URL
		u, parseErr := url.Parse(dsn)
		if parseErr != nil {
			err = errors.NewValidationError("invalid DSN format", parseErr)
			return
		}
		databaseName = strings.TrimPrefix(u.Path, "/")
	} else {
		// Try to detect from format
		if strings.Contains(dsn, "tcp(") || strings.Contains(dsn, "@tcp") {
			dbType = "mysql"
			// Extract database name from MySQL DSN: user:pass@tcp(host:port)/dbname
			parts := strings.Split(dsn, "/")
			if len(parts) > 1 {
				databaseName = strings.Split(parts[len(parts)-1], "?")[0]
			}
		} else {
			dbType = "postgres"
			// PostgreSQL key=value format
			if strings.Contains(dsn, "dbname=") {
				parts := strings.Split(dsn, "dbname=")
				if len(parts) > 1 {
					databaseName = strings.Fields(parts[1])[0]
				}
			}
		}
	}

	if databaseName == "" {
		err = errors.NewValidationError("could not extract database name from DSN", nil)
	}
	return
}

func convertDSN(dsn, dbType string) string {
	// Remove scheme prefix for database drivers
	dsn = strings.TrimPrefix(dsn, "postgres://")
	dsn = strings.TrimPrefix(dsn, "postgresql://")
	dsn = strings.TrimPrefix(dsn, "mysql://")
	return dsn
}

func filterTables(tables []introspect.Table, include, exclude []string) []introspect.Table {
	if len(include) == 0 && len(exclude) == 0 {
		return tables
	}

	// Create sets for faster lookup
	includeSet := make(map[string]bool)
	excludeSet := make(map[string]bool)

	for _, t := range include {
		includeSet[t] = true
	}
	for _, t := range exclude {
		excludeSet[t] = true
	}

	filtered := []introspect.Table{}
	for _, table := range tables {
		// If include list is specified, only include those tables
		if len(include) > 0 && !includeSet[table.Name] {
			continue
		}
		// Exclude tables in exclude list
		if excludeSet[table.Name] {
			continue
		}
		filtered = append(filtered, table)
	}

	return filtered
}

func sanitizePackageName(name string) string {
	// Replace invalid characters with underscores
	name = strings.ReplaceAll(name, ".", "_")
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, ":", "_")
	return strings.ToLower(name)
}

func generateLoader(outputPath string, schema *introspect.Schema) error {
	// Create loader.go file that imports all generated tables
	loaderPath := filepath.Join(outputPath, "loader.go")

	// Build package name from directory name
	dirName := filepath.Base(outputPath)
	pkgName := sanitizePackageName(dirName)

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("package %s\n\n", pkgName))
	builder.WriteString("// This file is auto-generated. Do not edit.\n\n")
	builder.WriteString("// TableGenerators returns all table generators in dependency order\n")
	builder.WriteString("func TableGenerators() []TableGenerator {\n")
	builder.WriteString("\treturn []TableGenerator{\n")

	// Add tables in topological order
	sortedTables, err := introspect.TopologySort(schema)
	if err != nil {
		// If there's a circular dependency, just use original order
		for _, table := range schema.Tables {
			structName := toPascalCase(table.Name)
			builder.WriteString(fmt.Sprintf("\t\t&%sTable{},\n", structName))
		}
	} else {
		for _, tableName := range sortedTables {
			structName := toPascalCase(tableName)
			builder.WriteString(fmt.Sprintf("\t\t&%sTable{},\n", structName))
		}
	}

	builder.WriteString("\t}\n")
	builder.WriteString("}\n")

	return os.WriteFile(loaderPath, []byte(builder.String()), 0644)
}

func toPascalCase(s string) string {
	parts := strings.Split(s, "_")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}
