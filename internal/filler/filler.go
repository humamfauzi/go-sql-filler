package filler

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/humamfauzi/go-sql-filler/internal/errors"
	"github.com/humamfauzi/go-sql-filler/internal/introspect"
	"github.com/humamfauzi/go-sql-filler/pkg/generator"
)

// Config holds the configuration for the filler
type Config struct {
	UseTransaction bool
	PurgeTables    bool
	BatchSize      int
	UniqueRetries  int  // Number of retries for unique constraint violations
	ShowProgress   bool // Show progress bars
	Verbose        bool // Verbose output
}

// DefaultConfig returns the default filler configuration
func DefaultConfig() *Config {
	return &Config{
		UseTransaction: false,
		PurgeTables:    false,
		BatchSize:      500,
		UniqueRetries:  5,
		ShowProgress:   true,
		Verbose:        false,
	}
}

// TableGenerator defines the interface for generated table structs
type TableGenerator interface {
	TableName() string
	RowCount() int
	Columns() []string
	Generators() []generator.Generator
}

// Filler is the main engine for filling databases with data
type Filler struct {
	db       *sql.DB
	schema   *introspect.Schema
	tables   map[string]TableGenerator
	config   *Config
	dbType   string // "postgres" or "mysql"
	progress *ProgressTracker
}

// NewFiller creates a new filler instance with validation
func NewFiller(db *sql.DB, schema *introspect.Schema, dbType string, config *Config) (*Filler, error) {
	if config == nil {
		config = DefaultConfig()
	}

	// Validate inputs
	if err := ValidateFillerInputs(db, schema, dbType, config); err != nil {
		return nil, err
	}

	return &Filler{
		db:     db,
		schema: schema,
		tables: make(map[string]TableGenerator),
		config: config,
		dbType: dbType,
	}, nil
}

// ValidateFillerInputs validates the filler configuration
func ValidateFillerInputs(db *sql.DB, schema *introspect.Schema, dbType string, config *Config) error {
	validator := errors.NewValidator()

	// Validate database connection
	if err := validator.ValidateDatabaseConnection(db); err != nil {
		return err
	}

	// Validate database type
	if err := validator.ValidateDatabaseType(dbType); err != nil {
		return err
	}

	// Validate schema
	if schema == nil {
		return errors.NewValidationError("schema cannot be nil", nil)
	}

	if len(schema.Tables) == 0 {
		return errors.NewValidationError("schema has no tables", nil)
	}

	// Validate config
	if err := validator.ValidateBatchSize(config.BatchSize); err != nil {
		return err
	}

	if err := validator.ValidateUniqueRetries(config.UniqueRetries); err != nil {
		return err
	}

	return nil
}

// RegisterTable registers a table generator
func (f *Filler) RegisterTable(table TableGenerator) {
	f.tables[table.TableName()] = table
}

// Fill fills the database with generated data
func (f *Filler) Fill(ctx context.Context) error {
	// Get topologically sorted table order
	tableOrder, err := introspect.TopologySort(f.schema)
	if err != nil {
		return errors.NewSchemaError("failed to sort tables by dependencies", err).
			AddContext("hint", "This usually indicates circular dependencies in foreign keys")
	}

	// Count registered tables
	registeredCount := 0
	for _, tableName := range tableOrder {
		if _, exists := f.tables[tableName]; exists {
			registeredCount++
		}
	}

	// Initialize progress tracker if enabled
	if f.config.ShowProgress {
		f.progress = NewProgressTracker(registeredCount, f.config.Verbose)
	}

	// Start transaction if enabled
	var tx *sql.Tx
	if f.config.UseTransaction {
		tx, err = f.db.BeginTx(ctx, nil)
		if err != nil {
			return errors.NewTransactionError("failed to begin transaction", err)
		}
		defer tx.Rollback() // Rollback if not committed
	}

	// Purge tables if enabled (in reverse order)
	if f.config.PurgeTables {
		if f.config.Verbose {
			fmt.Println("Purging tables...")
		}
		if err := f.purgeTables(ctx, tx, tableOrder); err != nil {
			return err // Already wrapped in error type
		}
	}

	// Setup all foreign key generators first
	if f.config.Verbose {
		fmt.Println("Setting up foreign key generators...")
	}
	if err := f.setupForeignKeyGenerators(ctx); err != nil {
		return err // Already wrapped in error type
	}

	// Validate foreign key constraints
	if f.config.Verbose {
		fmt.Println("Validating foreign key constraints...")
	}
	if err := f.validateForeignKeys(); err != nil {
		return err // Already wrapped in error type
	}

	// Fill tables in topological order
	for _, tableName := range tableOrder {
		tableGen, exists := f.tables[tableName]
		if !exists {
			// Table not registered, skip
			continue
		}

		if err := f.fillTable(ctx, tx, tableGen); err != nil {
			return errors.NewGenerationError(
				fmt.Sprintf("failed to fill table %s", tableName),
				err,
			).AddContext("table", tableName).
				AddContext("row_count", tableGen.RowCount())
		}
	}

	// Commit transaction if enabled
	if f.config.UseTransaction {
		if err := tx.Commit(); err != nil {
			return errors.NewTransactionError("failed to commit transaction", err)
		}
	}

	// Finish progress tracking
	if f.progress != nil {
		f.progress.Finish()
	}

	return nil
}

// purgeTables truncates all tables in reverse order
func (f *Filler) purgeTables(ctx context.Context, tx *sql.Tx, tableOrder []string) error {
	// Truncate in reverse order (children first)
	for i := len(tableOrder) - 1; i >= 0; i-- {
		tableName := tableOrder[i]

		var query string
		if f.dbType == "postgres" {
			query = fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", tableName)
		} else {
			query = fmt.Sprintf("TRUNCATE TABLE %s", tableName)
		}

		if tx != nil {
			_, err := tx.ExecContext(ctx, query)
			if err != nil {
				return fmt.Errorf("failed to truncate table %s: %w", tableName, err)
			}
		} else {
			_, err := f.db.ExecContext(ctx, query)
			if err != nil {
				return fmt.Errorf("failed to truncate table %s: %w", tableName, err)
			}
		}
	}

	return nil
}

// setupForeignKeyGenerators initializes all foreign key generators
func (f *Filler) setupForeignKeyGenerators(ctx context.Context) error {
	for _, tableGen := range f.tables {
		generators := tableGen.Generators()
		for _, gen := range generators {
			if setupGen, ok := gen.(generator.GeneratorWithSetup); ok {
				if err := setupGen.Setup(ctx, f.db); err != nil {
					return fmt.Errorf("failed to setup generator for table %s: %w",
						tableGen.TableName(), err)
				}
			}
		}
	}
	return nil
}

// validateForeignKeys validates that sufficient parent records exist for all foreign keys
func (f *Filler) validateForeignKeys() error {
	for _, tableGen := range f.tables {
		tableName := tableGen.TableName()
		rowCount := tableGen.RowCount()

		// Get table schema
		table := introspect.GetTableByName(f.schema, tableName)
		if table == nil {
			continue
		}

		// Check each foreign key
		columns := tableGen.Columns()
		generators := tableGen.Generators()

		for i, colName := range columns {
			// Find if this column is a foreign key
			for _, fk := range table.ForeignKeys {
				if fk.ColumnName == colName {
					// Check if this is a ForeignKeyGenerator
					if fkGen, ok := generators[i].(*generator.ForeignKeyGenerator); ok {
						poolSize := fkGen.GetPoolSize()

						// If the column is not nullable, we need at least 1 non-null value
						col := getColumn(table, colName)
						if col != nil && !col.Nullable && poolSize == 0 {
							return errors.NewConstraintError(
								fmt.Sprintf(
									"table %s requires foreign keys from %s.%s, but no records found",
									tableName, fk.RefTable, fk.RefColumn),
								nil,
							).AddContext("table", tableName).
								AddContext("column", colName).
								AddContext("reference_table", fk.RefTable).
								AddContext("reference_column", fk.RefColumn).
								AddContext("hint", "Please ensure parent table has data or make the column nullable")
						}

						// Warn if we might have distribution issues
						// For example, if we want to insert 1000 rows but only have 1 parent record
						if poolSize > 0 && poolSize < rowCount/100 {
							fmt.Printf("WARNING: table %s wants to insert %d rows but only has %d values in %s.%s. "+
								"This may result in poor data distribution.\n",
								tableName, rowCount, poolSize, fk.RefTable, fk.RefColumn)
						}
					}
				}
			}
		}
	}
	return nil
}

// fillTable fills a single table with generated data
func (f *Filler) fillTable(ctx context.Context, tx *sql.Tx, tableGen TableGenerator) error {
	tableName := tableGen.TableName()
	rowCount := tableGen.RowCount()
	columns := tableGen.Columns()
	generators := tableGen.Generators()

	// Start progress tracking for this table
	if f.progress != nil {
		f.progress.StartTable(tableName, rowCount)
		defer f.progress.FinishTable()
	}

	// Get table schema to filter out serial columns
	table := introspect.GetTableByName(f.schema, tableName)
	if table == nil {
		return fmt.Errorf("table %s not found in schema", tableName)
	}

	// Filter out serial/auto-increment columns (where generator returns nil)
	var activeColumns []string
	var activeGenerators []generator.Generator
	var activeIndices []int

	for i, col := range columns {
		column := getColumn(table, col)
		if column != nil && column.IsSerial {
			// Check if generator is enabled
			if seqGen, ok := generators[i].(*generator.SequenceGenerator); ok && !seqGen.Enabled {
				continue // Skip this column
			}
		}
		activeColumns = append(activeColumns, col)
		activeGenerators = append(activeGenerators, generators[i])
		activeIndices = append(activeIndices, i)
	}

	// Get unique constraints for this table
	uniqueTrackers := f.createUniqueTrackers(table, activeIndices, columns)

	// Generate and insert data in batches
	for offset := 0; offset < rowCount; offset += f.config.BatchSize {
		batchSize := f.config.BatchSize
		if offset+batchSize > rowCount {
			batchSize = rowCount - offset
		}

		if err := f.insertBatch(ctx, tx, tableName, activeColumns, activeGenerators,
			batchSize, uniqueTrackers); err != nil {
			return err
		}

		// Update progress
		if f.progress != nil {
			f.progress.UpdateTable(batchSize)
		}
	}

	return nil
}

// createUniqueTrackers creates unique value trackers for columns with unique constraints
func (f *Filler) createUniqueTrackers(table *introspect.Table, activeIndices []int, allColumns []string) map[int]*generator.UniqueTracker {
	trackers := make(map[int]*generator.UniqueTracker)

	for _, uc := range table.UniqueConstraints {
		// For single-column unique constraints
		if len(uc.Columns) == 1 {
			colName := uc.Columns[0]
			// Find the index in activeIndices
			for i, idx := range activeIndices {
				if allColumns[idx] == colName {
					trackers[i] = generator.NewUniqueTracker()
					break
				}
			}
		}
		// TODO: Multi-column unique constraints require more complex handling
	}

	return trackers
}

// insertBatch inserts a batch of rows
func (f *Filler) insertBatch(ctx context.Context, tx *sql.Tx, tableName string,
	columns []string, generators []generator.Generator, batchSize int,
	uniqueTrackers map[int]*generator.UniqueTracker) error {

	if batchSize == 0 {
		return nil
	}

	// Generate all values first
	values := make([][]interface{}, batchSize)
	for row := 0; row < batchSize; row++ {
		rowValues, err := f.generateRow(ctx, generators, uniqueTrackers)
		if err != nil {
			return fmt.Errorf("failed to generate row %d: %w", row, err)
		}
		values[row] = rowValues
	}

	// Build INSERT query
	query := f.buildInsertQuery(tableName, columns, batchSize)

	// Flatten values for query
	var flatValues []interface{}
	for _, rowVals := range values {
		flatValues = append(flatValues, rowVals...)
	}

	// Execute query
	if tx != nil {
		_, err := tx.ExecContext(ctx, query, flatValues...)
		return err
	}
	_, err := f.db.ExecContext(ctx, query, flatValues...)
	return err
}

// generateRow generates a single row of data with unique constraint handling
func (f *Filler) generateRow(ctx context.Context, generators []generator.Generator,
	uniqueTrackers map[int]*generator.UniqueTracker) ([]interface{}, error) {

	values := make([]interface{}, len(generators))

	for i, gen := range generators {
		var val interface{}
		var err error

		// If this column has a unique constraint, retry on collision
		if tracker, hasUnique := uniqueTrackers[i]; hasUnique {
			retries := 0
			for retries < f.config.UniqueRetries {
				val, err = gen.Generate(ctx)
				if err != nil {
					return nil, errors.NewGenerationError("failed to generate value", err).
						AddContext("column_index", i)
				}

				if tracker.IsUnique(val) {
					break // Value is unique
				}
				retries++
			}

			if retries >= f.config.UniqueRetries {
				return nil, errors.NewConstraintError(
					fmt.Sprintf("failed to generate unique value after %d retries", f.config.UniqueRetries),
					nil,
				).AddContext("column_index", i).
					AddContext("retries", f.config.UniqueRetries).
					AddContext("hint", "Consider increasing unique_retries or reducing row count")
			}
		} else {
			val, err = gen.Generate(ctx)
			if err != nil {
				return nil, errors.NewGenerationError("failed to generate value", err).
					AddContext("column_index", i)
			}
		}

		values[i] = val
	}

	return values, nil
}

// buildInsertQuery builds a bulk INSERT query
func (f *Filler) buildInsertQuery(tableName string, columns []string, rowCount int) string {
	var sb strings.Builder

	sb.WriteString("INSERT INTO ")
	sb.WriteString(tableName)
	sb.WriteString(" (")
	sb.WriteString(strings.Join(columns, ", "))
	sb.WriteString(") VALUES ")

	placeholderOffset := 0
	for row := 0; row < rowCount; row++ {
		if row > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString("(")
		for col := 0; col < len(columns); col++ {
			if col > 0 {
				sb.WriteString(", ")
			}
			placeholderOffset++
			if f.dbType == "postgres" {
				sb.WriteString(fmt.Sprintf("$%d", placeholderOffset))
			} else {
				sb.WriteString("?")
			}
		}
		sb.WriteString(")")
	}

	return sb.String()
}

// Helper function to get column by name
func getColumn(table *introspect.Table, columnName string) *introspect.Column {
	for i := range table.Columns {
		if table.Columns[i].Name == columnName {
			return &table.Columns[i]
		}
	}
	return nil
}
