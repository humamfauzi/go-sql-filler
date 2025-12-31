package introspect

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

// MySQLIntrospector implements Introspector for MySQL
type MySQLIntrospector struct{}

var _ Introspector = (*MySQLIntrospector)(nil)

// NewMySQLIntrospector creates a new MySQL introspector
func NewMySQLIntrospector() *MySQLIntrospector {
	return &MySQLIntrospector{}
}

// GetDatabaseType returns the database type
func (m *MySQLIntrospector) GetDatabaseType() string {
	return "mysql"
}

// IntrospectSchema reads the MySQL database schema
func (m *MySQLIntrospector) IntrospectSchema(ctx context.Context, db *sql.DB, databaseName string) (*Schema, error) {
	schema := &Schema{
		DatabaseName: databaseName,
		Tables:       []Table{},
	}

	// Get list of tables
	tables, err := m.getTables(ctx, db, databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to get tables: %w", err)
	}

	// For each table, get columns, primary keys, foreign keys, and unique constraints
	for _, tableName := range tables {
		table := Table{
			Name:              tableName,
			Columns:           []Column{},
			PrimaryKey:        []string{},
			ForeignKeys:       []ForeignKey{},
			UniqueConstraints: []UniqueConstraint{},
		}

		// Get columns
		columns, err := m.getColumns(ctx, db, databaseName, tableName)
		if err != nil {
			return nil, fmt.Errorf("failed to get columns for table %s: %w", tableName, err)
		}
		table.Columns = columns

		// Get primary key
		pk, err := m.getPrimaryKey(ctx, db, databaseName, tableName)
		if err != nil {
			return nil, fmt.Errorf("failed to get primary key for table %s: %w", tableName, err)
		}
		table.PrimaryKey = pk

		// Get foreign keys
		fks, err := m.getForeignKeys(ctx, db, databaseName, tableName)
		if err != nil {
			return nil, fmt.Errorf("failed to get foreign keys for table %s: %w", tableName, err)
		}
		table.ForeignKeys = fks

		// Get unique constraints
		ucs, err := m.getUniqueConstraints(ctx, db, databaseName, tableName)
		if err != nil {
			return nil, fmt.Errorf("failed to get unique constraints for table %s: %w", tableName, err)
		}
		table.UniqueConstraints = ucs

		schema.Tables = append(schema.Tables, table)
	}

	return schema, nil
}

// getTables retrieves all user tables from the database
func (m *MySQLIntrospector) getTables(ctx context.Context, db *sql.DB, databaseName string) ([]string, error) {
	query := `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = ? 
		  AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`

	rows, err := db.QueryContext(ctx, query, databaseName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, err
		}
		tables = append(tables, tableName)
	}

	return tables, rows.Err()
}

// getColumns retrieves all columns for a given table
func (m *MySQLIntrospector) getColumns(ctx context.Context, db *sql.DB, databaseName, tableName string) ([]Column, error) {
	query := `
		SELECT 
			column_name,
			data_type,
			is_nullable,
			column_default,
			character_maximum_length,
			numeric_precision,
			numeric_scale,
			extra
		FROM information_schema.columns
		WHERE table_schema = ?
		  AND table_name = ?
		ORDER BY ordinal_position
	`

	rows, err := db.QueryContext(ctx, query, databaseName, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []Column
	for rows.Next() {
		var col Column
		var isNullable string
		var defaultVal sql.NullString
		var maxLength sql.NullInt64
		var numPrecision sql.NullInt64
		var numScale sql.NullInt64
		var extra sql.NullString

		err := rows.Scan(
			&col.Name,
			&col.DataType,
			&isNullable,
			&defaultVal,
			&maxLength,
			&numPrecision,
			&numScale,
			&extra,
		)
		if err != nil {
			return nil, err
		}

		col.Nullable = (isNullable == "YES")
		if defaultVal.Valid {
			col.DefaultValue = &defaultVal.String
		}
		if maxLength.Valid {
			length := int(maxLength.Int64)
			col.MaxLength = &length
		}
		if numPrecision.Valid {
			prec := int(numPrecision.Int64)
			col.NumericPrecision = &prec
		}
		if numScale.Valid {
			scale := int(numScale.Int64)
			col.NumericScale = &scale
		}

		// Check if column is auto_increment
		if extra.Valid {
			col.IsSerial = strings.Contains(strings.ToLower(extra.String), "auto_increment")
		}

		columns = append(columns, col)
	}

	return columns, rows.Err()
}

// getPrimaryKey retrieves the primary key columns for a table
func (m *MySQLIntrospector) getPrimaryKey(ctx context.Context, db *sql.DB, databaseName, tableName string) ([]string, error) {
	query := `
		SELECT column_name
		FROM information_schema.key_column_usage
		WHERE table_schema = ?
		  AND table_name = ?
		  AND constraint_name = 'PRIMARY'
		ORDER BY ordinal_position
	`

	rows, err := db.QueryContext(ctx, query, databaseName, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pkColumns []string
	for rows.Next() {
		var colName string
		if err := rows.Scan(&colName); err != nil {
			return nil, err
		}
		pkColumns = append(pkColumns, colName)
	}

	return pkColumns, rows.Err()
}

// getForeignKeys retrieves all foreign key constraints for a table
func (m *MySQLIntrospector) getForeignKeys(ctx context.Context, db *sql.DB, databaseName, tableName string) ([]ForeignKey, error) {
	query := `
		SELECT
			kcu.column_name,
			kcu.referenced_table_name,
			kcu.referenced_column_name,
			rc.delete_rule,
			rc.update_rule
		FROM information_schema.key_column_usage kcu
		JOIN information_schema.referential_constraints rc
			ON kcu.constraint_name = rc.constraint_name
			AND kcu.table_schema = rc.constraint_schema
		WHERE kcu.table_schema = ?
			AND kcu.table_name = ?
			AND kcu.referenced_table_name IS NOT NULL
		ORDER BY kcu.ordinal_position
	`

	rows, err := db.QueryContext(ctx, query, databaseName, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fks []ForeignKey
	for rows.Next() {
		var fk ForeignKey
		err := rows.Scan(
			&fk.ColumnName,
			&fk.RefTable,
			&fk.RefColumn,
			&fk.OnDelete,
			&fk.OnUpdate,
		)
		if err != nil {
			return nil, err
		}
		fks = append(fks, fk)
	}

	return fks, rows.Err()
}

// getUniqueConstraints retrieves all unique constraints for a table
func (m *MySQLIntrospector) getUniqueConstraints(ctx context.Context, db *sql.DB, databaseName, tableName string) ([]UniqueConstraint, error) {
	query := `
		SELECT
			tc.constraint_name,
			GROUP_CONCAT(kcu.column_name ORDER BY kcu.ordinal_position) as columns
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
			AND tc.table_name = kcu.table_name
		WHERE tc.constraint_type = 'UNIQUE'
			AND tc.table_schema = ?
			AND tc.table_name = ?
		GROUP BY tc.constraint_name
	`

	rows, err := db.QueryContext(ctx, query, databaseName, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var constraints []UniqueConstraint
	for rows.Next() {
		var uc UniqueConstraint
		var columnsStr string
		err := rows.Scan(&uc.Name, &columnsStr)
		if err != nil {
			return nil, err
		}
		uc.Columns = strings.Split(columnsStr, ",")
		constraints = append(constraints, uc)
	}

	return constraints, rows.Err()
}
