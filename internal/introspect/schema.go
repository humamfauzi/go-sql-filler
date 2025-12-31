package introspect

import (
	"context"
	"database/sql"
)

// Schema represents the complete database schema
type Schema struct {
	DatabaseName string
	Host         string
	Port         int
	Tables       []Table
}

// Table represents a database table
type Table struct {
	Name              string
	Columns           []Column
	PrimaryKey        []string
	ForeignKeys       []ForeignKey
	UniqueConstraints []UniqueConstraint
}

// Column represents a table column
type Column struct {
	Name             string
	DataType         string
	Nullable         bool
	DefaultValue     *string
	MaxLength        *int
	NumericScale     *int
	NumericPrecision *int
	IsSerial         bool // Auto-increment/serial column
	IsUnique         bool
}

// ForeignKey represents a foreign key constraint
type ForeignKey struct {
	ColumnName string
	RefTable   string
	RefColumn  string
	OnDelete   string
	OnUpdate   string
}

// UniqueConstraint represents a unique constraint
type UniqueConstraint struct {
	Name    string
	Columns []string
}

// Introspector is the interface for database schema introspection
type Introspector interface {
	// IntrospectSchema reads the database schema and returns a Schema object
	IntrospectSchema(ctx context.Context, db *sql.DB, databaseName string) (*Schema, error)

	// GetDatabaseType returns the database type (postgres, mysql, etc.)
	GetDatabaseType() string
}
