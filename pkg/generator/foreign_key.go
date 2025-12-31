package generator

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
)

// ForeignKeyGenerator generates foreign key values by sampling from existing records
type ForeignKeyGenerator struct {
	RefTable      string
	RefColumn     string
	Strategy      string  // "random" or "sequential"
	Nullable      bool    // If true, null is treated as one of the possible values
	NullRatio     float64 // Ratio of null values (0.0 to 1.0), only used if Nullable is true
	Pool          []interface{}
	currentIndex  int
	setupComplete bool
}

// NewForeignKeyGenerator creates a new foreign key generator
func NewForeignKeyGenerator(refTable, refColumn string, nullable bool) *ForeignKeyGenerator {
	return &ForeignKeyGenerator{
		RefTable:  refTable,
		RefColumn: refColumn,
		Strategy:  "random",
		Nullable:  nullable,
		NullRatio: 0.2, // Default: 20% null values if nullable
		Pool:      []interface{}{},
	}
}

// Setup fetches valid foreign key values from the reference table
func (g *ForeignKeyGenerator) Setup(ctx context.Context, db *sql.DB) error {
	if g.setupComplete {
		return nil
	}

	query := fmt.Sprintf("SELECT %s FROM %s", g.RefColumn, g.RefTable)
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to query reference table %s: %w", g.RefTable, err)
	}
	defer rows.Close()

	g.Pool = []interface{}{}
	for rows.Next() {
		var val interface{}
		if err := rows.Scan(&val); err != nil {
			return fmt.Errorf("failed to scan reference value: %w", err)
		}
		g.Pool = append(g.Pool, val)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("error iterating reference rows: %w", err)
	}

	// If nullable, treat null as one of the values in the pool
	// According to the design: if we have 100 rows and 4 possible FK values,
	// null becomes the 5th value, so ~20 rows would have null FK
	if g.Nullable && len(g.Pool) > 0 {
		// Calculate how many nulls to add to the pool based on NullRatio
		// If NullRatio is 0.2, we want 20% of generated values to be null
		// So if pool has 4 values, we add 1 null placeholder (4/5 = 0.8, 1/5 = 0.2)
		nullCount := int(float64(len(g.Pool)) * g.NullRatio / (1.0 - g.NullRatio))
		if nullCount < 1 {
			nullCount = 1 // Always add at least one null if nullable
		}
		for i := 0; i < nullCount; i++ {
			g.Pool = append(g.Pool, nil)
		}
	}

	if len(g.Pool) == 0 {
		return fmt.Errorf("no values found in reference table %s.%s", g.RefTable, g.RefColumn)
	}

	g.setupComplete = true
	return nil
}

// Generate produces a foreign key value
func (g *ForeignKeyGenerator) Generate(ctx context.Context) (interface{}, error) {
	if !g.setupComplete {
		return nil, fmt.Errorf("foreign key generator not set up, call Setup() first")
	}

	if len(g.Pool) == 0 {
		return nil, fmt.Errorf("no valid references in %s.%s", g.RefTable, g.RefColumn)
	}

	var val interface{}

	switch g.Strategy {
	case "random":
		val = g.Pool[rand.Intn(len(g.Pool))]
	case "sequential":
		val = g.Pool[g.currentIndex%len(g.Pool)]
		g.currentIndex++
	default:
		val = g.Pool[rand.Intn(len(g.Pool))]
	}

	return val, nil
}

// GetPoolSize returns the number of available foreign key values (including nulls if applicable)
func (g *ForeignKeyGenerator) GetPoolSize() int {
	return len(g.Pool)
}

// Reset resets the sequential index
func (g *ForeignKeyGenerator) Reset() {
	g.currentIndex = 0
}
