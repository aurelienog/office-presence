package main

import (
	"fmt"
	"os"

	"github.com/aurelienog/office-presence/internal/config"
	"github.com/aurelienog/office-presence/internal/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	appLogger, err := logger.New(cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("initialize logger: %w", err)
	}

	appLogger.Info("application initialized",
		"server_port", cfg.ServerPort,
		"log_level", cfg.LogLevel,
		"request_timeout", cfg.RequestTimeout.String(),
	)

	return nil
}
