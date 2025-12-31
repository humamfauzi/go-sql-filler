package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/humamfauzi/go-sql-filler/internal/errors"
)

// Config represents the YAML configuration file structure
type Config struct {
	Databases []DatabaseConfig `yaml:"databases"`
}

// DatabaseConfig represents a single database configuration
type DatabaseConfig struct {
	Name          string   `yaml:"name"`           // Friendly name for this config
	DSN           string   `yaml:"dsn"`            // Database connection string
	Type          string   `yaml:"type"`           // "postgres" or "mysql"
	SchemaPath    string   `yaml:"schema_path"`    // Path to generated schema
	Transaction   bool     `yaml:"transaction"`    // Use transaction
	Purge         bool     `yaml:"purge"`          // Truncate tables before filling
	BatchSize     int      `yaml:"batch_size"`     // Batch size (default: 500)
	UniqueRetries int      `yaml:"unique_retries"` // Unique constraint retries (default: 5)
	Tables        []string `yaml:"tables"`         // Specific tables to fill (optional)
	ExcludeTables []string `yaml:"exclude_tables"` // Tables to exclude (optional)
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(path string) (*Config, error) {
	validator := errors.NewValidator()

	// Validate file exists and has correct extension
	if err := validator.ValidateConfigFile(path); err != nil {
		return nil, err
	}

	// Read file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.NewFileSystemError(
			fmt.Sprintf("failed to read config file: %s", path),
			err,
		)
	}

	// Parse YAML
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, errors.NewConfigurationError(
			"failed to parse YAML config",
			err,
		).AddContext("file", path)
	}

	// Validate config
	if err := ValidateConfig(&config); err != nil {
		return nil, err
	}

	// Set defaults
	applyDefaults(&config)

	return &config, nil
}

// ValidateConfig validates the loaded configuration
func ValidateConfig(config *Config) error {
	if len(config.Databases) == 0 {
		return errors.NewValidationError(
			"config must contain at least one database",
			nil,
		).AddContext("hint", "Add a database entry to the 'databases' array")
	}

	validator := errors.NewValidator()

	for i, db := range config.Databases {
		// Validate database type
		if err := validator.ValidateDatabaseType(db.Type); err != nil {
			return errors.NewValidationError(
				fmt.Sprintf("invalid database type in config entry %d", i),
				err,
			).AddContext("database_name", db.Name).
				AddContext("index", i)
		}

		// Validate DSN
		if err := validator.ValidateDSN(db.DSN, db.Type); err != nil {
			return errors.NewValidationError(
				fmt.Sprintf("invalid DSN in config entry %d", i),
				err,
			).AddContext("database_name", db.Name).
				AddContext("index", i)
		}

		// Validate batch size if specified
		if db.BatchSize > 0 {
			if err := validator.ValidateBatchSize(db.BatchSize); err != nil {
				return err
			}
		}

		// Validate unique retries if specified
		if db.UniqueRetries > 0 {
			if err := validator.ValidateUniqueRetries(db.UniqueRetries); err != nil {
				return err
			}
		}
	}

	return nil
}

// applyDefaults sets default values for unspecified fields
func applyDefaults(config *Config) {
	for i := range config.Databases {
		db := &config.Databases[i]

		if db.BatchSize == 0 {
			db.BatchSize = 500
		}

		if db.UniqueRetries == 0 {
			db.UniqueRetries = 5
		}

		if db.SchemaPath == "" {
			db.SchemaPath = "./schema"
		}
	}
}

// SaveConfig saves configuration to a YAML file
func SaveConfig(config *Config, path string) error {
	data, err := yaml.Marshal(config)
	if err != nil {
		return errors.NewConfigurationError(
			"failed to marshal config to YAML",
			err,
		)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return errors.NewFileSystemError(
			fmt.Sprintf("failed to write config file: %s", path),
			err,
		)
	}

	return nil
}

// GenerateExampleConfig creates an example configuration file
func GenerateExampleConfig() *Config {
	return &Config{
		Databases: []DatabaseConfig{
			{
				Name:          "my_postgres_db",
				DSN:           "postgres://user:password@localhost:5432/mydb?sslmode=disable",
				Type:          "postgres",
				SchemaPath:    "./schema/generated/localhost_mydb",
				Transaction:   true,
				Purge:         false,
				BatchSize:     500,
				UniqueRetries: 5,
				Tables:        []string{}, // Empty means all tables
				ExcludeTables: []string{"migrations", "schema_version"},
			},
			{
				Name:          "my_mysql_db",
				DSN:           "user:password@tcp(localhost:3306)/mydb?parseTime=true",
				Type:          "mysql",
				SchemaPath:    "./schema/generated/localhost_mydb",
				Transaction:   false,
				Purge:         true,
				BatchSize:     1000,
				UniqueRetries: 10,
				Tables:        []string{"users", "posts", "comments"},
				ExcludeTables: []string{},
			},
		},
	}
}
