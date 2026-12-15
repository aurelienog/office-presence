package logger

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// New creates a structured JSON logger with the specified log level.
func New(level string) (*slog.Logger, error) {
	level = strings.ToLower(strings.TrimSpace(level))

	var logLevel slog.Level

	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		return nil, fmt.Errorf("unsupported log level: %q", level)
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})

	return slog.New(handler), nil
}
