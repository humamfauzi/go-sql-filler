package codegen

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/humamfauzi/go-sql-filler/internal/errors"
	"github.com/humamfauzi/go-sql-filler/internal/introspect"
)

// Generator generates Go code from database schema
type Generator struct {
	schema      *introspect.Schema
	outputDir   string
	packageName string
}

// NewGenerator creates a new code generator
func NewGenerator(schema *introspect.Schema, outputDir string) *Generator {
	// Create package name from host and database
	// e.g., "localhost_mydb" or "192_168_1_100_testdb"
	pkgName := sanitizePackageName(fmt.Sprintf("%s_%s", schema.Host, schema.DatabaseName))

	return &Generator{
		schema:      schema,
		outputDir:   outputDir,
		packageName: pkgName,
	}
}

// Generate creates all Go files for the schema
func (g *Generator) Generate() error {
	// Validate schema
	if g.schema == nil {
		return errors.NewValidationError("schema cannot be nil", nil)
	}

	if len(g.schema.Tables) == 0 {
		return errors.NewValidationError("schema has no tables to generate", nil)
	}

	// Create output directory
	fullPath := filepath.Join(g.outputDir, g.packageName)
	if err := os.MkdirAll(fullPath, 0755); err != nil {
		return errors.NewFileSystemError(
			fmt.Sprintf("failed to create output directory: %s", fullPath),
			err,
		)
	}

	// Generate a file for each table
	for _, table := range g.schema.Tables {
		if err := g.generateTableFile(table, fullPath); err != nil {
			return errors.NewFileSystemError(
				fmt.Sprintf("failed to generate file for table %s", table.Name),
				err,
			).AddContext("table", table.Name).
				AddContext("output_path", fullPath)
		}
	}

	return nil
}

// generateTableFile generates a Go file for a single table
func (g *Generator) generateTableFile(table introspect.Table, outputPath string) error {
	data := struct {
		PackageName string
		Table       introspect.Table
		StructName  string
		Columns     []columnTemplateData
	}{
		PackageName: g.packageName,
		Table:       table,
		StructName:  toStructName(table.Name),
		Columns:     []columnTemplateData{},
	}

	// Process columns to determine generator types
	for _, col := range table.Columns {
		colData := columnTemplateData{
			Column:        col,
			FieldName:     toFieldName(col.Name),
			GeneratorType: g.determineGeneratorType(col, table),
			GeneratorInit: g.generateGeneratorInit(col, table),
		}
		data.Columns = append(data.Columns, colData)
	}

	// Execute template
	var buf bytes.Buffer
	if err := tableTemplate.Execute(&buf, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	// Format the generated code
	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		// If formatting fails, write unformatted code for debugging
		formatted = buf.Bytes()
	}

	// Write to file
	filename := filepath.Join(outputPath, fmt.Sprintf("%s_gen.go", table.Name))
	if err := os.WriteFile(filename, formatted, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// determineGeneratorType determines which generator to use based on column properties
func (g *Generator) determineGeneratorType(col introspect.Column, table introspect.Table) string {
	// Check if this column is a foreign key
	for _, fk := range table.ForeignKeys {
		if fk.ColumnName == col.Name {
			return "generator.ForeignKeyGenerator"
		}
	}

	// Serial/auto-increment columns
	if col.IsSerial {
		return "generator.SequenceGenerator"
	}

	// Smart type mapping based on column name and type
	colNameLower := strings.ToLower(col.Name)
	dataTypeLower := strings.ToLower(col.DataType)

	// Check column name patterns
	if strings.Contains(colNameLower, "email") {
		return "generator.EmailGenerator"
	}
	if strings.Contains(colNameLower, "phone") || strings.Contains(colNameLower, "tel") {
		return "generator.PhoneGenerator"
	}
	if strings.Contains(colNameLower, "url") || strings.Contains(colNameLower, "website") {
		return "generator.URLGenerator"
	}
	if strings.Contains(colNameLower, "address") {
		return "generator.AddressGenerator"
	}
	if strings.Contains(colNameLower, "city") {
		return "generator.CityGenerator"
	}
	if strings.Contains(colNameLower, "country") {
		return "generator.CountryGenerator"
	}
	if strings.Contains(colNameLower, "company") {
		return "generator.CompanyGenerator"
	}
	if strings.Contains(colNameLower, "username") || strings.Contains(colNameLower, "user_name") {
		return "generator.UsernameGenerator"
	}
	if strings.Contains(colNameLower, "name") && !strings.Contains(colNameLower, "file") {
		return "generator.NameGenerator"
	}
	if strings.Contains(colNameLower, "ip") && strings.Contains(colNameLower, "v4") {
		return "generator.IPv4Generator"
	}
	if strings.Contains(colNameLower, "ip") && strings.Contains(colNameLower, "v6") {
		return "generator.IPv6Generator"
	}

	// Type-based mapping
	switch {
	case strings.Contains(dataTypeLower, "int") || strings.Contains(dataTypeLower, "serial"):
		return "generator.IntGenerator"
	case strings.Contains(dataTypeLower, "float") || strings.Contains(dataTypeLower, "double") ||
		strings.Contains(dataTypeLower, "decimal") || strings.Contains(dataTypeLower, "numeric"):
		return "generator.FloatGenerator"
	case strings.Contains(dataTypeLower, "bool"):
		return "generator.BoolGenerator"
	case strings.Contains(dataTypeLower, "uuid"):
		return "generator.UUIDGenerator"
	case strings.Contains(dataTypeLower, "json"):
		return "generator.JSONGenerator"
	case strings.Contains(dataTypeLower, "date") || strings.Contains(dataTypeLower, "time"):
		return "generator.DateTimeGenerator"
	case strings.Contains(dataTypeLower, "char") || strings.Contains(dataTypeLower, "text"):
		// For text fields, check if it's long text
		if strings.Contains(dataTypeLower, "text") && !strings.Contains(dataTypeLower, "tiny") {
			return "generator.TextGenerator"
		}
		return "generator.StringGenerator"
	default:
		return "generator.StringGenerator"
	}
}

// generateGeneratorInit generates the initialization code for a generator
func (g *Generator) generateGeneratorInit(col introspect.Column, table introspect.Table) string {
	// Check if this column is a foreign key
	for _, fk := range table.ForeignKeys {
		if fk.ColumnName == col.Name {
			return fmt.Sprintf("generator.NewForeignKeyGenerator(%q, %q, %t)",
				fk.RefTable, fk.RefColumn, col.Nullable)
		}
	}

	// Serial/auto-increment columns
	if col.IsSerial {
		return "generator.NewSequenceGenerator()"
	}

	genType := g.determineGeneratorType(col, table)

	// Generate initialization with appropriate defaults
	switch genType {
	case "generator.IntGenerator":
		return "&generator.IntGenerator{Min: 1, Max: 1000000}"
	case "generator.FloatGenerator":
		return "&generator.FloatGenerator{Min: 0.0, Max: 1000000.0, Precision: 2}"
	case "generator.BoolGenerator":
		return "generator.NewBoolGenerator()"
	case "generator.StringGenerator":
		maxLen := 20
		if col.MaxLength != nil && *col.MaxLength < maxLen {
			maxLen = *col.MaxLength
		}
		return fmt.Sprintf("&generator.StringGenerator{MinLength: 5, MaxLength: %d}", maxLen)
	case "generator.DateTimeGenerator":
		return "generator.NewDateTimeGenerator()"
	case "generator.UUIDGenerator":
		return "generator.NewUUIDGenerator()"
	case "generator.EmailGenerator":
		return "generator.NewEmailGenerator()"
	case "generator.PhoneGenerator":
		return "generator.NewPhoneGenerator()"
	case "generator.NameGenerator":
		return "generator.NewNameGenerator()"
	case "generator.URLGenerator":
		return "generator.NewURLGenerator()"
	case "generator.AddressGenerator":
		return "generator.NewAddressGenerator()"
	case "generator.CityGenerator":
		return "generator.NewCityGenerator()"
	case "generator.CountryGenerator":
		return "generator.NewCountryGenerator()"
	case "generator.CompanyGenerator":
		return "generator.NewCompanyGenerator()"
	case "generator.TextGenerator":
		return "&generator.TextGenerator{ParagraphCount: 1, SentenceCount: 3, WordCount: 10}"
	case "generator.IPv4Generator":
		return "generator.NewIPv4Generator()"
	case "generator.IPv6Generator":
		return "generator.NewIPv6Generator()"
	case "generator.UsernameGenerator":
		return "generator.NewUsernameGenerator()"
	case "generator.JSONGenerator":
		return "generator.NewJSONGenerator()"
	default:
		return "generator.NewStringGenerator()"
	}
}

// columnTemplateData holds data for template execution
type columnTemplateData struct {
	Column        introspect.Column
	FieldName     string
	GeneratorType string
	GeneratorInit string
}

// Utility functions
func toStructName(tableName string) string {
	return toPascalCase(tableName) + "Table"
}

func toFieldName(columnName string) string {
	return toPascalCase(columnName)
}

func toPascalCase(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})
	for i, word := range words {
		words[i] = strings.Title(strings.ToLower(word))
	}
	return strings.Join(words, "")
}

func sanitizePackageName(s string) string {
	// Replace invalid characters with underscores
	s = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return '_'
	}, s)

	// Ensure it starts with a letter
	if len(s) > 0 && s[0] >= '0' && s[0] <= '9' {
		s = "db_" + s
	}

	return strings.ToLower(s)
}

// Template for generated table files
var tableTemplate = template.Must(template.New("table").Parse(`// Code generated by go-sql-filler. DO NOT EDIT.
package {{.PackageName}}

import (
	"github.com/humamfauzi/go-sql-filler/pkg/generator"
)

// {{.StructName}} represents the {{.Table.Name}} table
type {{.StructName}} struct {
	tableName string
	rowCount  int
{{- range .Columns}}
	{{.FieldName}} generator.Generator // {{.Column.Name}} ({{.Column.DataType}})
{{- end}}
}

// New{{.StructName}} creates a new {{.StructName}} with default generators
func New{{.StructName}}() *{{.StructName}} {
	return &{{.StructName}}{
		tableName: "{{.Table.Name}}",
		rowCount:  100, // Default row count, can be customized
{{- range .Columns}}
		{{.FieldName}}: {{.GeneratorInit}},
{{- end}}
	}
}

// TableName returns the table name
func (t *{{.StructName}}) TableName() string {
	return t.tableName
}

// RowCount returns the number of rows to generate
func (t *{{.StructName}}) RowCount() int {
	return t.rowCount
}

// SetRowCount sets the number of rows to generate
func (t *{{.StructName}}) SetRowCount(count int) {
	t.rowCount = count
}

// Columns returns the column names in order
func (t *{{.StructName}}) Columns() []string {
	return []string{
{{- range .Columns}}
		"{{.Column.Name}}",
{{- end}}
	}
}

// Generators returns the generators in column order
func (t *{{.StructName}}) Generators() []generator.Generator {
	return []generator.Generator{
{{- range .Columns}}
		t.{{.FieldName}},
{{- end}}
	}
}
`))
