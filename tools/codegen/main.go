package main

import (
	"fmt"
	"log"
	"os"

	"github.com/rusmanplatd/supabase-go"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "types":
		generateTypes()
	case "crud":
		generateCRUD()
	case "client":
		generateClient()
	case "models":
		generateModels()
	case "version":
		fmt.Printf("codegen v%s\n", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Supabase Code Generator - Generate boilerplate code from schema

USAGE:
  codegen <command> [options]

COMMANDS:
  types      Generate type definitions from schema
  crud       Generate CRUD operations for tables
  client     Generate typed client wrapper
  models     Generate complete models (types + CRUD)
  version    Show version
  help       Show this help

GLOBAL OPTIONS:
  --url string       Supabase project URL (or $SUPABASE_URL)
  --key string       Service role key (or $SUPABASE_SERVICE_ROLE_KEY)
  --output string    Output directory (default: ./generated)
  --package string   Package name (default: generated)
  --verbose          Verbose output

EXAMPLES:
  # Generate types
  codegen types --url https://xxx.supabase.co --key your-key

  # Generate CRUD for specific table
  codegen crud --table users --output ./repository

  # Generate complete client
  codegen client --output ./client

  # Generate everything
  codegen models --output ./internal/database

For more information on each command, run:
  codegen <command> --help`)
}

func generateTypes() {
	cfg := parseGlobalFlags()
	cfg.Command = "types"
	cfg = parseTypesFlags(cfg)

	if err := validateConfig(cfg); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	client, err := createClient(cfg)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	gen := NewTypesGenerator(client, cfg)
	if err := gen.Generate(); err != nil {
		log.Fatalf("Failed to generate types: %v", err)
	}

	log.Printf("Successfully generated types in %s", cfg.Output)
}

func generateCRUD() {
	cfg := parseGlobalFlags()
	cfg.Command = "crud"
	cfg = parseCRUDFlags(cfg)

	if err := validateConfig(cfg); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	if cfg.Table == "" {
		log.Fatal("Table name is required (use --table)")
	}

	client, err := createClient(cfg)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	gen := NewCRUDGenerator(client, cfg)
	if err := gen.Generate(); err != nil {
		log.Fatalf("Failed to generate CRUD: %v", err)
	}

	log.Printf("Successfully generated CRUD operations in %s", cfg.Output)
}

func generateClient() {
	cfg := parseGlobalFlags()
	cfg.Command = "client"
	cfg = parseClientFlags(cfg)

	if err := validateConfig(cfg); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	client, err := createClient(cfg)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	gen := NewClientGenerator(client, cfg)
	if err := gen.Generate(); err != nil {
		log.Fatalf("Failed to generate client: %v", err)
	}

	log.Printf("Successfully generated client in %s", cfg.Output)
}

func generateModels() {
	cfg := parseGlobalFlags()
	cfg.Command = "models"
	cfg = parseModelsFlags(cfg)

	if err := validateConfig(cfg); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	client, err := createClient(cfg)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Generate types
	if cfg.Verbose {
		log.Println("Generating types...")
	}
	typesGen := NewTypesGenerator(client, cfg)
	if err := typesGen.Generate(); err != nil {
		log.Fatalf("Failed to generate types: %v", err)
	}

	// Generate CRUD for all tables
	if cfg.Verbose {
		log.Println("Generating CRUD operations...")
	}
	crudGen := NewCRUDGenerator(client, cfg)
	if err := crudGen.GenerateAll(); err != nil {
		log.Fatalf("Failed to generate CRUD: %v", err)
	}

	// Generate client
	if cfg.Verbose {
		log.Println("Generating client wrapper...")
	}
	clientGen := NewClientGenerator(client, cfg)
	if err := clientGen.Generate(); err != nil {
		log.Fatalf("Failed to generate client: %v", err)
	}

	log.Printf("Successfully generated complete models in %s", cfg.Output)
}

func createClient(cfg *Config) (*supabase.Client, error) {
	return supabase.NewClient(cfg.URL, cfg.Key, &supabase.ClientOptions{
		DB: &supabase.DBOptions{
			Schema: cfg.Schema,
		},
	})
}

func validateConfig(cfg *Config) error {
	if cfg.URL == "" {
		return fmt.Errorf("Supabase URL is required (use --url or $SUPABASE_URL)")
	}
	if cfg.Key == "" {
		return fmt.Errorf("Supabase service role key is required (use --key or $SUPABASE_SERVICE_ROLE_KEY)")
	}
	if cfg.Package == "" {
		return fmt.Errorf("package name cannot be empty")
	}
	return nil
}
