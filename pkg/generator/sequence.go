package generator

import (
	"context"
	"sync"
)

// SequenceGenerator generates sequential values (for auto-increment/serial columns)
// Note: This is typically NOT used during filling, as databases handle auto-increment.
// However, it's provided for cases where users want to explicitly set values.
type SequenceGenerator struct {
	Start   int64
	Step    int64
	current int64
	mu      sync.Mutex
	Enabled bool // If false, returns nil (let DB handle it)
}

// NewSequenceGenerator creates a new sequence generator
func NewSequenceGenerator() *SequenceGenerator {
	return &SequenceGenerator{
		Start:   1,
		Step:    1,
		current: 1,
		Enabled: false, // By default, let DB handle auto-increment
	}
}

// Generate produces the next sequential value
func (g *SequenceGenerator) Generate(ctx context.Context) (interface{}, error) {
	if !g.Enabled {
		// Return nil to let the database handle auto-increment
		return nil, nil
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	val := g.current
	g.current += g.Step
	return val, nil
}

// Reset resets the sequence to the start value
func (g *SequenceGenerator) Reset() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.current = g.Start
}

// GetCurrent returns the current value without incrementing
func (g *SequenceGenerator) GetCurrent() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.current
}

// SetCurrent sets the current value
func (g *SequenceGenerator) SetCurrent(val int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.current = val
}
