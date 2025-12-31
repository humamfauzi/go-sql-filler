package generator

import (
	"context"
	"database/sql"
)

// Generator is the interface that all data generators must implement
type Generator interface {
	// Generate produces a single value
	Generate(ctx context.Context) (interface{}, error)
}

// GeneratorWithSetup is an optional interface for generators that need initialization
// This is useful for generators that need to query the database (e.g., ForeignKeyGenerator)
type GeneratorWithSetup interface {
	Generator
	// Setup initializes the generator with database access
	Setup(ctx context.Context, db *sql.DB) error
}

// UniqueTracker tracks generated values to ensure uniqueness
type UniqueTracker struct {
	seen map[interface{}]bool
}

// NewUniqueTracker creates a new unique value tracker
func NewUniqueTracker() *UniqueTracker {
	return &UniqueTracker{
		seen: make(map[interface{}]bool),
	}
}

// IsUnique checks if a value has been seen before
func (u *UniqueTracker) IsUnique(value interface{}) bool {
	if u.seen[value] {
		return false
	}
	u.seen[value] = true
	return true
}

// Reset clears the tracker
func (u *UniqueTracker) Reset() {
	u.seen = make(map[interface{}]bool)
}
