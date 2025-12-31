package errors

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Validator provides validation utilities
type Validator struct{}

// NewValidator creates a new validator
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateDSN validates a database connection string
func (v *Validator) ValidateDSN(dsn string, dbType string) error {
	if dsn == "" {
		return NewValidationError("DSN cannot be empty", nil)
	}

	// Parse DSN based on database type
	switch dbType {
	case "postgres":
		return v.validatePostgresDSN(dsn)
	case "mysql":
		return v.validateMySQLDSN(dsn)
	default:
		return NewValidationError(fmt.Sprintf("unsupported database type: %s", dbType), nil)
	}
}

// validatePostgresDSN validates a PostgreSQL connection string
func (v *Validator) validatePostgresDSN(dsn string) error {
	// PostgreSQL DSN format: postgres://user:pass@host:port/dbname?params
	// or: host=localhost port=5432 user=user password=pass dbname=db

	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		_, err := url.Parse(dsn)
		if err != nil {
			return NewValidationError("invalid PostgreSQL DSN format", err)
		}
	} else {
		// Key-value format
		requiredKeys := []string{"dbname"}
		for _, key := range requiredKeys {
			if !strings.Contains(dsn, key+"=") {
				return NewValidationError(fmt.Sprintf("PostgreSQL DSN missing required parameter: %s", key), nil)
			}
		}
	}

	return nil
}

// validateMySQLDSN validates a MySQL connection string
func (v *Validator) validateMySQLDSN(dsn string) error {
	// MySQL DSN format: user:pass@tcp(host:port)/dbname?params
	if !strings.Contains(dsn, "/") {
		return NewValidationError("invalid MySQL DSN format: missing database name", nil)
	}

	return nil
}

// ValidateDatabaseConnection tests the database connection
func (v *Validator) ValidateDatabaseConnection(db *sql.DB) error {
	if db == nil {
		return NewConnectionError("database connection is nil", nil)
	}

	if err := db.Ping(); err != nil {
		return NewConnectionError("failed to ping database", err)
	}

	return nil
}

// ValidateOutputDirectory validates and prepares the output directory
func (v *Validator) ValidateOutputDirectory(path string) error {
	if path == "" {
		return NewValidationError("output directory path cannot be empty", nil)
	}

	// Check if path exists
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Try to create it
			if err := os.MkdirAll(path, 0755); err != nil {
				return NewFileSystemError(fmt.Sprintf("failed to create output directory: %s", path), err)
			}
			return nil
		}
		return NewFileSystemError(fmt.Sprintf("failed to access output directory: %s", path), err)
	}

	// Check if it's a directory
	if !info.IsDir() {
		return NewValidationError(fmt.Sprintf("output path is not a directory: %s", path), nil)
	}

	// Check write permissions
	testFile := filepath.Join(path, ".write-test")
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		return NewFileSystemError(fmt.Sprintf("output directory is not writable: %s", path), err)
	}
	os.Remove(testFile)

	return nil
}

// ValidateTableNames validates a list of table names
func (v *Validator) ValidateTableNames(names []string, availableTables []string) error {
	if len(names) == 0 {
		return nil // Empty list is valid (means all tables)
	}

	availableMap := make(map[string]bool)
	for _, table := range availableTables {
		availableMap[table] = true
	}

	var invalidTables []string
	for _, name := range names {
		if !availableMap[name] {
			invalidTables = append(invalidTables, name)
		}
	}

	if len(invalidTables) > 0 {
		return NewValidationError(
			fmt.Sprintf("invalid table names: %s", strings.Join(invalidTables, ", ")),
			nil,
		).AddContext("available_tables", availableTables)
	}

	return nil
}

// ValidateRowCount validates the row count for table filling
func (v *Validator) ValidateRowCount(count int) error {
	if count < 0 {
		return NewValidationError("row count cannot be negative", nil)
	}

	if count > 10000000 { // 10 million
		return NewValidationError(
			fmt.Sprintf("row count %d exceeds maximum limit of 10,000,000", count),
			nil,
		)
	}

	return nil
}

// ValidateBatchSize validates the batch size configuration
func (v *Validator) ValidateBatchSize(size int) error {
	if size < 1 {
		return NewValidationError("batch size must be at least 1", nil)
	}

	if size > 10000 {
		return NewValidationError(
			fmt.Sprintf("batch size %d exceeds maximum limit of 10,000", size),
			nil,
		)
	}

	return nil
}

// ValidateUniqueRetries validates the unique retry configuration
func (v *Validator) ValidateUniqueRetries(retries int) error {
	if retries < 1 {
		return NewValidationError("unique retries must be at least 1", nil)
	}

	if retries > 100 {
		return NewValidationError(
			fmt.Sprintf("unique retries %d exceeds maximum limit of 100", retries),
			nil,
		)
	}

	return nil
}

// ValidateConfigFile validates a configuration file path
func (v *Validator) ValidateConfigFile(path string) error {
	if path == "" {
		return NewValidationError("config file path cannot be empty", nil)
	}

	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewFileSystemError(fmt.Sprintf("config file does not exist: %s", path), err)
		}
		return NewFileSystemError(fmt.Sprintf("failed to access config file: %s", path), err)
	}

	if info.IsDir() {
		return NewValidationError(fmt.Sprintf("config path is a directory, not a file: %s", path), nil)
	}

	// Validate file extension
	ext := filepath.Ext(path)
	validExts := []string{".yaml", ".yml", ".json"}
	isValid := false
	for _, validExt := range validExts {
		if ext == validExt {
			isValid = true
			break
		}
	}

	if !isValid {
		return NewValidationError(
			fmt.Sprintf("config file must have .yaml, .yml, or .json extension, got: %s", ext),
			nil,
		)
	}

	return nil
}

// ValidateSchemaPath validates a generated schema directory path
func (v *Validator) ValidateSchemaPath(path string) error {
	if path == "" {
		return NewValidationError("schema path cannot be empty", nil)
	}

	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewFileSystemError(fmt.Sprintf("schema directory does not exist: %s", path), err)
		}
		return NewFileSystemError(fmt.Sprintf("failed to access schema directory: %s", path), err)
	}

	if !info.IsDir() {
		return NewValidationError(fmt.Sprintf("schema path is not a directory: %s", path), nil)
	}

	// Check if directory contains any .go files
	files, err := filepath.Glob(filepath.Join(path, "*.go"))
	if err != nil {
		return NewFileSystemError("failed to read schema directory", err)
	}

	if len(files) == 0 {
		return NewValidationError(
			fmt.Sprintf("schema directory contains no Go files: %s", path),
			nil,
		).AddContext("hint", "Did you run 'go-sql-filler generate' first?")
	}

	return nil
}

// ValidateDatabaseType validates the database type
func (v *Validator) ValidateDatabaseType(dbType string) error {
	validTypes := []string{"postgres", "mysql"}

	for _, valid := range validTypes {
		if dbType == valid {
			return nil
		}
	}

	return NewValidationError(
		fmt.Sprintf("invalid database type: %s (supported: %s)",
			dbType, strings.Join(validTypes, ", ")),
		nil,
	)
}

// ValidateHostDatabase validates host and database name format
func (v *Validator) ValidateHostDatabase(host, database string) error {
	if host == "" {
		return NewValidationError("host cannot be empty", nil)
	}

	if database == "" {
		return NewValidationError("database name cannot be empty", nil)
	}

	// Validate database name (basic SQL identifier rules)
	if !isValidIdentifier(database) {
		return NewValidationError(
			fmt.Sprintf("invalid database name: %s (must be a valid SQL identifier)", database),
			nil,
		)
	}

	return nil
}

// Helper function to check if string is a valid SQL identifier
func isValidIdentifier(s string) bool {
	if len(s) == 0 {
		return false
	}

	// First character must be letter or underscore
	firstChar := s[0]
	if !((firstChar >= 'a' && firstChar <= 'z') ||
		(firstChar >= 'A' && firstChar <= 'Z') ||
		firstChar == '_') {
		return false
	}

	// Remaining characters can be letters, numbers, or underscores
	for _, c := range s[1:] {
		if !((c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') ||
			c == '_') {
			return false
		}
	}

	return true
}
