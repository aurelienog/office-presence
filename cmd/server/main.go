package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/aurelienog/office-presence/internal/config"
	"github.com/aurelienog/office-presence/internal/httpserver"
	"github.com/aurelienog/office-presence/internal/logger"
	"github.com/aurelienog/office-presence/internal/repository/sqlite"
	"github.com/aurelienog/office-presence/internal/service"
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

	db, err := initializeDatabase(
		cfg.DatabaseDriver,
		cfg.DatabaseURL,
	)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			appLogger.Error(
				"failed to close database connection",
				"error", err,
			)
		}
	}()

	server := buildHTTPServer(cfg, db, appLogger)

	appLogger.Info("application initialized",
		"server_port", cfg.ServerPort,
		"log_level", cfg.LogLevel,
		"request_timeout", cfg.RequestTimeout.String(),
		"database_driver", cfg.DatabaseDriver,
	)

	return runHTTPServer(server, appLogger)
}

// initializeDatabase prepares the database directory and opens SQLite.
func initializeDatabase(
	databaseDriver string,
	databaseURL string,
) (*sql.DB, error) {
	if databaseDriver != "sqlite" {
		return nil, fmt.Errorf(
			"unsupported database driver: %q",
			databaseDriver,
		)
	}

	databaseDirectory := filepath.Dir(databaseURL)

	if err := os.MkdirAll(databaseDirectory, 0755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	db, err := sqlite.Open(context.Background(), databaseURL)
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	return db, nil
}

// buildHTTPServer constructs the application dependencies and HTTP server.
func buildHTTPServer(
	cfg *config.Config,
	db *sql.DB,
	appLogger *slog.Logger,
) *http.Server {
	userRepository := sqlite.NewUserRepository(db)
	userService := service.NewUserService(userRepository)

	apiServer := httpserver.NewServer(
		userService,
		db,
		appLogger,
		cfg.RequestTimeout,
	)

	return &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.ServerPort),
		Handler: apiServer.Handler(),
	}
}
