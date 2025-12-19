// Package main is the entry point for the ergonnection CLI.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/mgpai22/ergonnection-go/internal/api"
	"github.com/mgpai22/ergonnection-go/internal/config"
	"github.com/mgpai22/ergonnection-go/internal/logging"
)

// Version is the application version
const Version = "v0.1.0"

// run executes the main application logic and returns an exit code
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ergonnection", flag.ContinueOnError)
	fs.SetOutput(stderr)

	configPath := fs.String("config", "config/config.yaml", "Path to configuration file")
	showVersion := fs.Bool("version", false, "Show version and exit")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	if *showVersion {
		fmt.Fprintf(stdout, "ergonnection %s (Go port)\n", Version)
		return 0
	}

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(stderr, "Error loading configuration: %v\n", err)
		return 1
	}

	// Initialize logging
	logger, err := logging.New(logging.Config{
		Level:      cfg.Logging.Level,
		File:       cfg.Logging.File,
		MaxSizeMB:  cfg.Logging.MaxSizeMB,
		MaxBackups: cfg.Logging.MaxBackups,
		MaxAgeDays: cfg.Logging.MaxAgeDays,
		Compress:   cfg.Logging.Compress,
	})
	if err != nil {
		fmt.Fprintf(stderr, "Error initializing logger: %v\n", err)
		return 1
	}
	defer func() {
		_ = logger.Sync()
	}()

	logger.Info("Configuration loaded")

	// Create and run application
	app := api.NewApp(cfg, logger)
	if err := app.Run(); err != nil {
		logger.Error("Application error")
		return 1
	}

	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}


