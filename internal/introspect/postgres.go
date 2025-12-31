package introspect

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/lib/pq"
)

// PostgresIntrospector implements Introspector for PostgreSQL
type PostgresIntrospector struct{}

var _ Introspector = (*PostgresIntrospector)(nil)

// NewPostgresIntrospector creates a new PostgreSQL introspector
func NewPostgresIntrospector() *PostgresIntrospector {
	return &PostgresIntrospector{}
}

// GetDatabaseType returns the database type
func (p *PostgresIntrospector) GetDatabaseType() string {
	return "postgres"
}

// IntrospectSchema reads the PostgreSQL database schema
func (p *PostgresIntrospector) IntrospectSchema(ctx context.Context, db *sql.DB, databaseName string) (*Schema, error) {
	schema := &Schema{
		DatabaseName: databaseName,
		Tables:       []Table{},
	}

	// Get list of tables
	tables, err := p.getTables(ctx, db)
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
		columns, err := p.getColumns(ctx, db, tableName)
		if err != nil {
			return nil, fmt.Errorf("failed to get columns for table %s: %w", tableName, err)
		}
		table.Columns = columns

		// Get primary key
		pk, err := p.getPrimaryKey(ctx, db, tableName)
		if err != nil {
			return nil, fmt.Errorf("failed to get primary key for table %s: %w", tableName, err)
		}
		table.PrimaryKey = pk

		// Get foreign keys
		fks, err := p.getForeignKeys(ctx, db, tableName)
		if err != nil {
			return nil, fmt.Errorf("failed to get foreign keys for table %s: %w", tableName, err)
		}
		table.ForeignKeys = fks

		// Get unique constraints
		ucs, err := p.getUniqueConstraints(ctx, db, tableName)
		if err != nil {
			return nil, fmt.Errorf("failed to get unique constraints for table %s: %w", tableName, err)
		}
		table.UniqueConstraints = ucs

		schema.Tables = append(schema.Tables, table)
	}

	return schema, nil
}

// getTables retrieves all user tables from the database
func (p *PostgresIntrospector) getTables(ctx context.Context, db *sql.DB) ([]string, error) {
	query := `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = 'public' 
		  AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`

	rows, err := db.QueryContext(ctx, query)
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
func (p *PostgresIntrospector) getColumns(ctx context.Context, db *sql.DB, tableName string) ([]Column, error) {
	query := `
		SELECT 
			c.column_name,
			c.data_type,
			c.is_nullable,
			c.column_default,
			c.character_maximum_length,
			c.numeric_precision,
			c.numeric_scale,
			CASE 
				WHEN c.column_default LIKE 'nextval%' THEN true
				ELSE false
			END as is_serial
		FROM information_schema.columns c
		WHERE c.table_schema = 'public'
		  AND c.table_name = $1
		ORDER BY c.ordinal_position
	`

	rows, err := db.QueryContext(ctx, query, tableName)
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

		err := rows.Scan(
			&col.Name,
			&col.DataType,
			&isNullable,
			&defaultVal,
			&maxLength,
			&numPrecision,
			&numScale,
			&col.IsSerial,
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

		columns = append(columns, col)
	}

	return columns, rows.Err()
}

// getPrimaryKey retrieves the primary key columns for a table
func (p *PostgresIntrospector) getPrimaryKey(ctx context.Context, db *sql.DB, tableName string) ([]string, error) {
	query := `
		SELECT a.attname
		FROM pg_index i
		JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
		WHERE i.indrelid = $1::regclass
		  AND i.indisprimary
		ORDER BY array_position(i.indkey, a.attnum)
	`

	rows, err := db.QueryContext(ctx, query, tableName)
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
func (p *PostgresIntrospector) getForeignKeys(ctx context.Context, db *sql.DB, tableName string) ([]ForeignKey, error) {
	query := `
		SELECT
			kcu.column_name,
			ccu.table_name AS foreign_table_name,
			ccu.column_name AS foreign_column_name,
			rc.delete_rule,
			rc.update_rule
		FROM information_schema.table_constraints AS tc
		JOIN information_schema.key_column_usage AS kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage AS ccu
			ON ccu.constraint_name = tc.constraint_name
			AND ccu.table_schema = tc.table_schema
		JOIN information_schema.referential_constraints AS rc
			ON rc.constraint_name = tc.constraint_name
		WHERE tc.constraint_type = 'FOREIGN KEY'
			AND tc.table_name = $1
			AND tc.table_schema = 'public'
	`

	rows, err := db.QueryContext(ctx, query, tableName)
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
func (p *PostgresIntrospector) getUniqueConstraints(ctx context.Context, db *sql.DB, tableName string) ([]UniqueConstraint, error) {
	query := `
		SELECT
			tc.constraint_name,
			string_agg(kcu.column_name, ',' ORDER BY kcu.ordinal_position) as columns
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
		WHERE tc.constraint_type = 'UNIQUE'
			AND tc.table_name = $1
			AND tc.table_schema = 'public'
		GROUP BY tc.constraint_name
	`

	rows, err := db.QueryContext(ctx, query, tableName)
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
