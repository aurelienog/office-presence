package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config contains the application configuration.
type Config struct {
	ServerPort     int
	LogLevel       string
	RequestTimeout time.Duration
	DatabaseDriver string
	DatabaseURL    string
}

type serverConfig struct {
	port           int
	logLevel       string
	requestTimeout time.Duration
}

type databaseConfig struct {
	driver string
	url    string
}

// Load reads and validates the application configuration.
func Load() (*Config, error) {
	server, err := loadServerConfig()
	if err != nil {
		return nil, fmt.Errorf("load server configuration: %w", err)
	}

	database, err := loadDatabaseConfig()
	if err != nil {
		return nil, fmt.Errorf("load database configuration: %w", err)
	}

	return &Config{
		ServerPort:     server.port,
		LogLevel:       server.logLevel,
		RequestTimeout: server.requestTimeout,
		DatabaseDriver: database.driver,
		DatabaseURL:    database.url,
	}, nil
}

// loadServerConfig reads and validates HTTP server settings.
func loadServerConfig() (*serverConfig, error) {
	portValue, err := getEnv("SERVER_PORT", "8080")
	if err != nil {
		return nil, err
	}

	port, err := strconv.Atoi(portValue)
	if err != nil {
		return nil, fmt.Errorf("SERVER_PORT must be an integer: %w", err)
	}

	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("SERVER_PORT must be between 1 and 65535")
	}

	logLevel, err := getEnv("LOG_LEVEL", "info")
	if err != nil {
		return nil, err
	}

	logLevel = strings.ToLower(logLevel)

	switch logLevel {
	case "debug", "info", "warn", "error":
	default:
		return nil, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error")
	}

	timeoutValue, err := getEnv("REQUEST_TIMEOUT", "5s")
	if err != nil {
		return nil, err
	}

	timeout, err := time.ParseDuration(timeoutValue)
	if err != nil {
		return nil, fmt.Errorf("invalid REQUEST_TIMEOUT: %w", err)
	}

	if timeout <= 0 {
		return nil, fmt.Errorf("REQUEST_TIMEOUT must be positive")
	}

	return &serverConfig{
		port:           port,
		logLevel:       logLevel,
		requestTimeout: timeout,
	}, nil
}

// loadDatabaseConfig reads and validates database settings.
func loadDatabaseConfig() (*databaseConfig, error) {
	driver, err := getEnv("DATABASE_DRIVER", "sqlite")
	if err != nil {
		return nil, err
	}

	driver = strings.ToLower(driver)

	if driver != "sqlite" {
		return nil, fmt.Errorf("unsupported DATABASE_DRIVER: %q", driver)
	}

	databaseURL, err := getEnv("DATABASE_URL", "./data/users.db")
	if err != nil {
		return nil, err
	}

	return &databaseConfig{
		driver: driver,
		url:    databaseURL,
	}, nil
}

// getEnv returns an environment variable or its default value.
func getEnv(key, defaultValue string) (string, error) {
	value, exists := os.LookupEnv(key)

	if !exists {
		return defaultValue, nil
	}

	value = strings.TrimSpace(value)

	if value == "" {
		return "", fmt.Errorf("%s cannot be empty", key)
	}

	return value, nil
}
