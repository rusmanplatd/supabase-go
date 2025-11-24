package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/rusmanplatd/supabase-go"
)

const version = "0.1.0"

type Config struct {
	URL           string
	Key           string
	Output        string
	Schema        string
	Package       string
	Tables        []string
	Exclude       []string
	WithJSONTags  bool
	WithDBTags    bool
	WithRelations bool
	TemplateFile  string
	Verbose       bool
}

func main() {
	cfg := parseFlags()

	if err := validate(cfg); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	if cfg.Verbose {
		log.Printf("Schema Generator v%s", version)
		log.Printf("Connecting to: %s", cfg.URL)
		log.Printf("Schema: %s", cfg.Schema)
		log.Printf("Output: %s", cfg.Output)
	}

	// Initialize Supabase client
	client, err := supabase.NewClient(cfg.URL, cfg.Key, &supabase.ClientOptions{
		DB: &supabase.DBOptions{
			Schema: cfg.Schema,
		},
	})
	if err != nil {
		log.Fatalf("Failed to create Supabase client: %v", err)
	}
	defer client.Close()

	// Initialize generator
	gen := NewGenerator(client, cfg)

	// Introspect schema
	if cfg.Verbose {
		log.Println("Introspecting schema...")
	}

	schema, err := gen.IntrospectSchema()
	if err != nil {
		log.Fatalf("Failed to introspect schema: %v", err)
	}

	if len(schema.Tables) == 0 {
		log.Fatal("No tables found in schema")
	}

	if cfg.Verbose {
		log.Printf("Found %d tables", len(schema.Tables))
	}

	// Generate code
	if cfg.Verbose {
		log.Println("Generating code...")
	}

	if err := gen.Generate(schema); err != nil {
		log.Fatalf("Failed to generate code: %v", err)
	}

	log.Printf("Successfully generated types in %s", cfg.Output)
}

func parseFlags() *Config {
	cfg := &Config{}

	// Required flags
	flag.StringVar(&cfg.URL, "url", os.Getenv("SUPABASE_URL"), "Supabase project URL")
	flag.StringVar(&cfg.Key, "key", os.Getenv("SUPABASE_SERVICE_ROLE_KEY"), "Supabase service role key")

	// Optional flags
	flag.StringVar(&cfg.Output, "output", "./models", "Output directory")
	flag.StringVar(&cfg.Schema, "schema", "public", "Database schema")
	flag.StringVar(&cfg.Package, "package", "models", "Go package name")

	var tables string
	flag.StringVar(&tables, "tables", "", "Comma-separated list of tables (default: all)")

	var exclude string
	flag.StringVar(&exclude, "exclude", "", "Comma-separated list of tables to exclude")

	flag.BoolVar(&cfg.WithJSONTags, "with-json-tags", true, "Include JSON struct tags")
	flag.BoolVar(&cfg.WithDBTags, "with-db-tags", true, "Include DB struct tags")
	flag.BoolVar(&cfg.WithRelations, "with-relationships", true, "Generate relationship fields")
	flag.StringVar(&cfg.TemplateFile, "template", "", "Custom template file")
	flag.BoolVar(&cfg.Verbose, "verbose", false, "Verbose output")

	showVersion := flag.Bool("version", false, "Show version")
	showHelp := flag.Bool("help", false, "Show help")

	flag.Parse()

	if *showVersion {
		fmt.Printf("schema-gen v%s\n", version)
		os.Exit(0)
	}

	if *showHelp {
		printHelp()
		os.Exit(0)
	}

	// Parse table lists
	if tables != "" {
		cfg.Tables = strings.Split(tables, ",")
		for i := range cfg.Tables {
			cfg.Tables[i] = strings.TrimSpace(cfg.Tables[i])
		}
	}

	if exclude != "" {
		cfg.Exclude = strings.Split(exclude, ",")
		for i := range cfg.Exclude {
			cfg.Exclude[i] = strings.TrimSpace(cfg.Exclude[i])
		}
	}

	return cfg
}

func validate(cfg *Config) error {
	if cfg.URL == "" {
		return fmt.Errorf("Supabase URL is required (use --url or SUPABASE_URL)")
	}

	if cfg.Key == "" {
		return fmt.Errorf("Supabase service role key is required (use --key or SUPABASE_SERVICE_ROLE_KEY)")
	}

	if cfg.Package == "" {
		return fmt.Errorf("package name cannot be empty")
	}

	return nil
}

func printHelp() {
	fmt.Println(`Schema Type Generator - Generate Go types from Supabase schema

USAGE:
  schema-gen [options]

REQUIRED:
  --url string    Supabase project URL (or SUPABASE_URL env var)
  --key string    Supabase service role key (or SUPABASE_SERVICE_ROLE_KEY env var)

OPTIONS:
  --output string              Output directory (default: ./models)
  --schema string              Database schema (default: public)
  --package string             Go package name (default: models)
  --tables string              Comma-separated list of tables
  --exclude string             Comma-separated tables to exclude
  --with-json-tags bool        Include JSON struct tags (default: true)
  --with-db-tags bool          Include DB struct tags (default: true)
  --with-relationships bool    Generate relationship fields (default: true)
  --template string            Custom template file
  --verbose                    Verbose output
  --version                    Show version
  --help                       Show this help

EXAMPLES:
  # Generate types for all tables
  schema-gen --url https://xxx.supabase.co --key your-key

  # Generate specific tables only
  schema-gen --url https://xxx.supabase.co --key your-key --tables users,posts

  # Use custom package name
  schema-gen --url https://xxx.supabase.co --key your-key --package domain

  # Exclude tables
  schema-gen --url https://xxx.supabase.co --key your-key --exclude migrations

ENVIRONMENT VARIABLES:
  SUPABASE_URL                 Supabase project URL
  SUPABASE_SERVICE_ROLE_KEY    Service role key

For more information, visit: https://github.com/rusmanplatd/supabase-go`)
}
