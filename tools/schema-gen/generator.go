package main

import (
	"context"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
	"time"

	"github.com/rusmanplatd/supabase-go"
)

// Schema represents the database schema
type Schema struct {
	Name   string
	Tables []Table
}

// Table represents a database table
type Table struct {
	Name        string
	Columns     []Column
	PrimaryKey  []string
	ForeignKeys []ForeignKey
}

// Column represents a table column
type Column struct {
	Name         string
	Type         string
	IsNullable   bool
	IsPrimaryKey bool
	DefaultValue *string
}

// ForeignKey represents a foreign key relationship
type ForeignKey struct {
	Column           string
	ReferencedTable  string
	ReferencedColumn string
}

// Generator handles code generation
type Generator struct {
	client   *supabase.Client
	config   *Config
	template *template.Template
}

// NewGenerator creates a new generator instance
func NewGenerator(client *supabase.Client, config *Config) *Generator {
	gen := &Generator{
		client: client,
		config: config,
	}

	// Load template
	if config.TemplateFile != "" {
		tmpl, err := template.ParseFiles(config.TemplateFile)
		if err != nil {
			panic(fmt.Sprintf("Failed to parse template: %v", err))
		}
		gen.template = tmpl
	} else {
		gen.template = template.Must(template.New("default").Parse(defaultTemplate))
	}

	return gen
}

// IntrospectSchema introspects the database schema
func (g *Generator) IntrospectSchema() (*Schema, error) {
	ctx := context.Background()

	schema := &Schema{
		Name:   g.config.Schema,
		Tables: []Table{},
	}

	// Get tables from information_schema
	type TableInfo struct {
		TableName string `json:"table_name"`
	}

	var tables []TableInfo
	query := g.client.DB.From("information_schema.tables").
		Select("table_name").
		Eq("table_schema", g.config.Schema).
		Eq("table_type", "BASE TABLE")

	// Filter tables if specified
	if len(g.config.Tables) > 0 {
		query = query.In("table_name", convertToInterfaces(g.config.Tables))
	}

	// Exclude tables if specified
	if len(g.config.Exclude) > 0 {
		query = query.Not("table_name", "in", fmt.Sprintf("(%s)", strings.Join(quoteStrings(g.config.Exclude), ",")))
	}

	_, err := query.ExecuteWithContext(ctx, &tables)
	if err != nil {
		return nil, fmt.Errorf("failed to get tables: %w", err)
	}

	// Get columns and foreign keys for each table
	for _, t := range tables {
		table, err := g.introspectTable(ctx, t.TableName)
		if err != nil {
			return nil, fmt.Errorf("failed to introspect table %s: %w", t.TableName, err)
		}
		schema.Tables = append(schema.Tables, *table)
	}

	return schema, nil
}

// introspectTable introspects a single table
func (g *Generator) introspectTable(ctx context.Context, tableName string) (*Table, error) {
	table := &Table{
		Name:    tableName,
		Columns: []Column{},
	}

	// Get columns
	type ColumnInfo struct {
		ColumnName    string  `json:"column_name"`
		DataType      string  `json:"data_type"`
		IsNullable    string  `json:"is_nullable"`
		ColumnDefault *string `json:"column_default"`
	}

	var columns []ColumnInfo
	_, err := g.client.DB.From("information_schema.columns").
		Select("column_name,data_type,is_nullable,column_default").
		Eq("table_schema", g.config.Schema).
		Eq("table_name", tableName).
		Order("ordinal_position", &supabase.OrderOptions{Ascending: true}).
		ExecuteWithContext(ctx, &columns)
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	for _, c := range columns {
		table.Columns = append(table.Columns, Column{
			Name:         c.ColumnName,
			Type:         c.DataType,
			IsNullable:   c.IsNullable == "YES",
			DefaultValue: c.ColumnDefault,
		})
	}

	// Get primary key
	type KeyInfo struct {
		ColumnName string `json:"column_name"`
	}

	var pkColumns []KeyInfo
	_, err = g.client.DB.From("information_schema.table_constraints").
		Select("kcu.column_name").
		Eq("tc.table_schema", g.config.Schema).
		Eq("tc.table_name", tableName).
		Eq("tc.constraint_type", "PRIMARY KEY").
		ExecuteWithContext(ctx, &pkColumns)

	// Mark primary key columns
	for _, pk := range pkColumns {
		table.PrimaryKey = append(table.PrimaryKey, pk.ColumnName)
		for i := range table.Columns {
			if table.Columns[i].Name == pk.ColumnName {
				table.Columns[i].IsPrimaryKey = true
			}
		}
	}

	// Get foreign keys if relationships are enabled
	if g.config.WithRelations {
		type FKInfo struct {
			ColumnName        string `json:"column_name"`
			ForeignTableName  string `json:"foreign_table_name"`
			ForeignColumnName string `json:"foreign_column_name"`
		}

		var fks []FKInfo
		_, err = g.client.DB.From("information_schema.key_column_usage").
			Select("column_name,referenced_table_name as foreign_table_name,referenced_column_name as foreign_column_name").
			Eq("table_schema", g.config.Schema).
			Eq("table_name", tableName).
			Not("referenced_table_name", "is", "null").
			ExecuteWithContext(ctx, &fks)

		for _, fk := range fks {
			table.ForeignKeys = append(table.ForeignKeys, ForeignKey{
				Column:           fk.ColumnName,
				ReferencedTable:  fk.ForeignTableName,
				ReferencedColumn: fk.ForeignColumnName,
			})
		}
	}

	return table, nil
}

// Generate generates code for the schema
func (g *Generator) Generate(schema *Schema) error {
	// Create output directory
	if err := os.MkdirAll(g.config.Output, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate file for each table
	for _, table := range schema.Tables {
		if err := g.generateTable(table); err != nil {
			return fmt.Errorf("failed to generate table %s: %w", table.Name, err)
		}
	}

	return nil
}

// generateTable generates code for a single table
func (g *Generator) generateTable(table Table) error {
	data := g.prepareTemplateData(table)

	// Execute template
	var buf strings.Builder
	if err := g.template.Execute(&buf, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	// Format code
	formatted, err := format.Source([]byte(buf.String()))
	if err != nil {
		// If formatting fails, write unformatted code for debugging
		formatted = []byte(buf.String())
	}

	// Write to file
	filename := filepath.Join(g.config.Output, toSnakeCase(table.Name)+".go")
	if err := os.WriteFile(filename, formatted, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	if g.config.Verbose {
		fmt.Printf("  Generated: %s\n", filename)
	}

	return nil
}

// prepareTemplateData prepares data for template execution
func (g *Generator) prepareTemplateData(table Table) map[string]interface{} {
	// Collect required imports
	imports := make(map[string]bool)

	fields := []map[string]string{}
	for _, col := range table.Columns {
		goType := g.mapType(col.Type, col.IsNullable)
		if needsTimeImport(goType) {
			imports["time"] = true
		}
		if needsJSONImport(goType) {
			imports["encoding/json"] = true
		}

		field := map[string]string{
			"Name":    toPascalCase(col.Name),
			"Type":    goType,
			"JSONTag": col.Name,
			"DBTag":   col.Name,
		}

		// Add omitempty for nullable fields
		if col.IsNullable && g.config.WithJSONTags {
			field["JSONTag"] = col.Name + ",omitempty"
		}

		fields = append(fields, field)
	}

	// Add relationship fields
	if g.config.WithRelations {
		for _, fk := range table.ForeignKeys {
			refType := toPascalCase(fk.ReferencedTable)
			fields = append(fields, map[string]string{
				"Name":    refType,
				"Type":    "*" + refType,
				"JSONTag": toSnakeCase(fk.ReferencedTable) + ",omitempty",
				"DBTag":   "-",
			})
		}
	}

	// Convert imports map to sorted slice
	importList := []string{}
	for imp := range imports {
		importList = append(importList, imp)
	}
	sort.Strings(importList)

	return map[string]interface{}{
		"Package":   g.config.Package,
		"Imports":   importList,
		"TypeName":  toPascalCase(table.Name),
		"TableName": table.Name,
		"Fields":    fields,
		"Timestamp": time.Now().Format(time.RFC3339),
	}
}

// mapType maps PostgreSQL types to Go types
func (g *Generator) mapType(pgType string, isNullable bool) string {
	var goType string

	switch strings.ToUpper(pgType) {
	case "UUID":
		goType = "string"
	case "TEXT", "VARCHAR", "CHAR", "CHARACTER VARYING":
		goType = "string"
	case "INTEGER", "INT", "INT4":
		goType = "int"
	case "BIGINT", "INT8":
		goType = "int64"
	case "SMALLINT", "INT2":
		goType = "int16"
	case "BOOLEAN", "BOOL":
		goType = "bool"
	case "REAL", "FLOAT4":
		goType = "float32"
	case "DOUBLE PRECISION", "FLOAT8":
		goType = "float64"
	case "NUMERIC", "DECIMAL":
		goType = "float64"
	case "TIMESTAMP", "TIMESTAMPTZ", "TIMESTAMP WITH TIME ZONE", "TIMESTAMP WITHOUT TIME ZONE":
		goType = "time.Time"
	case "DATE":
		goType = "time.Time"
	case "TIME", "TIMETZ", "TIME WITH TIME ZONE", "TIME WITHOUT TIME ZONE":
		goType = "time.Time"
	case "JSON", "JSONB":
		goType = "json.RawMessage"
	case "BYTEA":
		goType = "[]byte"
	default:
		// Handle array types
		if strings.HasPrefix(pgType, "ARRAY") || strings.HasPrefix(pgType, "_") {
			goType = "[]interface{}"
		} else {
			goType = "interface{}"
		}
	}

	// Make nullable fields pointers (except for time.Time and slices)
	if isNullable && goType != "time.Time" && !strings.HasPrefix(goType, "[]") && goType != "json.RawMessage" {
		goType = "*" + goType
	}

	return goType
}

// Helper functions

func needsTimeImport(goType string) bool {
	return strings.Contains(goType, "time.Time")
}

func needsJSONImport(goType string) bool {
	return strings.Contains(goType, "json.RawMessage")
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

func toSnakeCase(s string) string {
	return strings.ToLower(s)
}

func convertToInterfaces(strs []string) []interface{} {
	result := make([]interface{}, len(strs))
	for i, s := range strs {
		result[i] = s
	}
	return result
}

func quoteStrings(strs []string) []string {
	result := make([]string, len(strs))
	for i, s := range strs {
		result[i] = fmt.Sprintf("'%s'", s)
	}
	return result
}

// Default template
const defaultTemplate = `// Code generated by schema-gen. DO NOT EDIT.
// Generated at: {{.Timestamp}}

package {{.Package}}
{{if .Imports}}
import (
{{range .Imports}}	"{{.}}"
{{end}})
{{end}}

// {{.TypeName}} represents a row in the {{.TableName}} table
type {{.TypeName}} struct {
{{range .Fields}}	{{.Name}} {{.Type}} ` + "`json:\"{{.JSONTag}}\" db:\"{{.DBTag}}\"`" + `
{{end}}}
`
