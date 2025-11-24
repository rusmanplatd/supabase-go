package main

import (
	"flag"
	"os"
	"strings"
)

type Config struct {
	// Global
	Command string
	URL     string
	Key     string
	Output  string
	Package string
	Schema  string
	Verbose bool

	// Types specific
	Tables  []string
	Exclude []string

	// CRUD specific
	Table          string
	WithFilters    bool
	WithPagination bool

	// Client specific
	WithAuth    bool
	WithStorage bool

	// Template
	TemplateFile string
}

func parseGlobalFlags() *Config {
	return &Config{
		URL:     os.Getenv("SUPABASE_URL"),
		Key:     os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
		Output:  "./generated",
		Package: "generated",
		Schema:  "public",
	}
}

func parseTypesFlags(cfg *Config) *Config {
	fs := flag.NewFlagSet("types", flag.ExitOnError)

	fs.StringVar(&cfg.URL, "url", cfg.URL, "Supabase URL")
	fs.StringVar(&cfg.Key, "key", cfg.Key, "Service role key")
	fs.StringVar(&cfg.Output, "output", cfg.Output, "Output directory")
	fs.StringVar(&cfg.Package, "package", cfg.Package, "Package name")
	fs.StringVar(&cfg.Schema, "schema", cfg.Schema, "Database schema")
	fs.BoolVar(&cfg.Verbose, "verbose", false, "Verbose output")

	var tables, exclude string
	fs.StringVar(&tables, "tables", "", "Tables to include")
	fs.StringVar(&exclude, "exclude", "", "Tables to exclude")

	fs.Parse(os.Args[2:])

	if tables != "" {
		cfg.Tables = strings.Split(tables, ",")
	}
	if exclude != "" {
		cfg.Exclude = strings.Split(exclude, ",")
	}

	return cfg
}

func parseCRUDFlags(cfg *Config) *Config {
	fs := flag.NewFlagSet("crud", flag.ExitOnError)

	fs.StringVar(&cfg.URL, "url", cfg.URL, "Supabase URL")
	fs.StringVar(&cfg.Key, "key", cfg.Key, "Service role key")
	fs.StringVar(&cfg.Output, "output", cfg.Output, "Output directory")
	fs.StringVar(&cfg.Package, "package", cfg.Package, "Package name")
	fs.StringVar(&cfg.Table, "table", "", "Table name")
	fs.BoolVar(&cfg.WithFilters, "with-filters", true, "Generate filter methods")
	fs.BoolVar(&cfg.WithPagination, "with-pagination", true, "Generate pagination")
	fs.BoolVar(&cfg.Verbose, "verbose", false, "Verbose output")

	fs.Parse(os.Args[2:])

	return cfg
}

func parseClientFlags(cfg *Config) *Config {
	fs := flag.NewFlagSet("client", flag.ExitOnError)

	fs.StringVar(&cfg.URL, "url", cfg.URL, "Supabase URL")
	fs.StringVar(&cfg.Key, "key", cfg.Key, "Service role key")
	fs.StringVar(&cfg.Output, "output", cfg.Output, "Output directory")
	fs.StringVar(&cfg.Package, "package", cfg.Package, "Package name")
	fs.BoolVar(&cfg.WithAuth, "with-auth", true, "Include auth helpers")
	fs.BoolVar(&cfg.WithStorage, "with-storage", true, "Include storage helpers")
	fs.BoolVar(&cfg.Verbose, "verbose", false, "Verbose output")

	fs.Parse(os.Args[2:])

	return cfg
}

func parseModelsFlags(cfg *Config) *Config {
	fs := flag.NewFlagSet("models", flag.ExitOnError)

	fs.StringVar(&cfg.URL, "url", cfg.URL, "Supabase URL")
	fs.StringVar(&cfg.Key, "key", cfg.Key, "Service role key")
	fs.StringVar(&cfg.Output, "output", cfg.Output, "Output directory")
	fs.StringVar(&cfg.Package, "package", cfg.Package, "Package name")
	fs.StringVar(&cfg.Schema, "schema", cfg.Schema, "Database schema")
	fs.BoolVar(&cfg.Verbose, "verbose", false, "Verbose output")

	fs.Parse(os.Args[2:])

	return cfg
}
