package generator

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

// IntGenerator generates random integers
type IntGenerator struct {
	Min int64
	Max int64
}

// NewIntGenerator creates a new integer generator with default range
func NewIntGenerator() *IntGenerator {
	return &IntGenerator{
		Min: 0,
		Max: 1000000,
	}
}

// Generate produces a random integer
func (g *IntGenerator) Generate(ctx context.Context) (interface{}, error) {
	if g.Max <= g.Min {
		return g.Min, nil
	}
	return g.Min + rand.Int63n(g.Max-g.Min+1), nil
}

// FloatGenerator generates random floating-point numbers
type FloatGenerator struct {
	Min       float64
	Max       float64
	Precision int // Number of decimal places
}

// NewFloatGenerator creates a new float generator
func NewFloatGenerator() *FloatGenerator {
	return &FloatGenerator{
		Min:       0.0,
		Max:       1000000.0,
		Precision: 2,
	}
}

// Generate produces a random float
func (g *FloatGenerator) Generate(ctx context.Context) (interface{}, error) {
	val := g.Min + rand.Float64()*(g.Max-g.Min)

	// Round to specified precision
	multiplier := float64(1)
	for i := 0; i < g.Precision; i++ {
		multiplier *= 10
	}
	return float64(int64(val*multiplier)) / multiplier, nil
}

// BoolGenerator generates random boolean values
type BoolGenerator struct {
	TrueProbability float64 // 0.0 to 1.0
}

// NewBoolGenerator creates a new boolean generator
func NewBoolGenerator() *BoolGenerator {
	return &BoolGenerator{
		TrueProbability: 0.5,
	}
}

// Generate produces a random boolean
func (g *BoolGenerator) Generate(ctx context.Context) (interface{}, error) {
	return rand.Float64() < g.TrueProbability, nil
}

// StringGenerator generates random strings
type StringGenerator struct {
	MinLength int
	MaxLength int
	Charset   string
}

// NewStringGenerator creates a new string generator
func NewStringGenerator() *StringGenerator {
	return &StringGenerator{
		MinLength: 5,
		MaxLength: 20,
		Charset:   "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789",
	}
}

// Generate produces a random string
func (g *StringGenerator) Generate(ctx context.Context) (interface{}, error) {
	length := g.MinLength
	if g.MaxLength > g.MinLength {
		length = g.MinLength + rand.Intn(g.MaxLength-g.MinLength+1)
	}

	if length <= 0 {
		return "", nil
	}

	result := make([]byte, length)
	for i := range result {
		result[i] = g.Charset[rand.Intn(len(g.Charset))]
	}
	return string(result), nil
}

// DateTimeGenerator generates random timestamps
type DateTimeGenerator struct {
	MinTime time.Time
	MaxTime time.Time
}

// NewDateTimeGenerator creates a new datetime generator
func NewDateTimeGenerator() *DateTimeGenerator {
	now := time.Now()
	return &DateTimeGenerator{
		MinTime: now.AddDate(-1, 0, 0), // 1 year ago
		MaxTime: now,
	}
}

// Generate produces a random timestamp
func (g *DateTimeGenerator) Generate(ctx context.Context) (interface{}, error) {
	minUnix := g.MinTime.Unix()
	maxUnix := g.MaxTime.Unix()

	if maxUnix <= minUnix {
		return g.MinTime, nil
	}

	delta := maxUnix - minUnix
	sec := minUnix + rand.Int63n(delta)
	return time.Unix(sec, 0), nil
}

// UUIDGenerator generates UUIDs
type UUIDGenerator struct{}

// NewUUIDGenerator creates a new UUID generator
func NewUUIDGenerator() *UUIDGenerator {
	return &UUIDGenerator{}
}

// Generate produces a UUID v4
func (g *UUIDGenerator) Generate(ctx context.Context) (interface{}, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, fmt.Errorf("failed to generate UUID: %w", err)
	}
	return id.String(), nil
}

// JSONGenerator generates simple JSON objects
type JSONGenerator struct {
	Template string // Optional JSON template
}

// NewJSONGenerator creates a new JSON generator
func NewJSONGenerator() *JSONGenerator {
	return &JSONGenerator{}
}

// Generate produces a simple JSON object
func (g *JSONGenerator) Generate(ctx context.Context) (interface{}, error) {
	if g.Template != "" {
		return g.Template, nil
	}
	// Generate a simple random JSON object
	return fmt.Sprintf(`{"id": %d, "value": "%s"}`, rand.Intn(10000), randomString(10)), nil
}

// EnumGenerator selects from predefined values
type EnumGenerator struct {
	Values []interface{}
}

// NewEnumGenerator creates a new enum generator
func NewEnumGenerator(values []interface{}) *EnumGenerator {
	return &EnumGenerator{
		Values: values,
	}
}

// Generate selects a random value from the enum
func (g *EnumGenerator) Generate(ctx context.Context) (interface{}, error) {
	if len(g.Values) == 0 {
		return nil, fmt.Errorf("enum generator has no values")
	}
	return g.Values[rand.Intn(len(g.Values))], nil
}

// Helper function for random string generation
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[rand.Intn(len(charset))]
	}
	return string(result)
}

func init() {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())
}
