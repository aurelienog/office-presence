package logger

import (
	"log/slog"
	"testing"
)

func TestNewValidLevels(t *testing.T) {
	tests := []struct {
		name  string
		level string
	}{
		{name: "debug level", level: "debug"},
		{name: "info level", level: "info"},
		{name: "warn level", level: "warn"},
		{name: "error level", level: "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := New(tt.level)

			if err != nil {
				t.Fatalf("New(%q) returned unexpected error: %v", tt.level, err)
			}

			if logger == nil {
				t.Fatal("New returned a nil logger")
			}
		})
	}
}

func TestNewInvalidLevels(t *testing.T) {
	tests := []struct {
		name  string
		level string
	}{
		{name: "invalid level", level: "trace"},
		{name: "empty level", level: ""},
		{name: "whitespace level", level: "   "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := New(tt.level)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			if logger != nil {
				t.Fatal("expected a nil logger for invalid level")
			}
		})
	}
}

func TestNewNormalizesLevel(t *testing.T) {
	tests := []struct {
		name  string
		level string
	}{
		{name: "uppercase level", level: "DEBUG"},
		{name: "mixed case level", level: "Info"},
		{name: "level with whitespace", level: " warn "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := New(tt.level)

			if err != nil {
				t.Fatalf("New(%q) returned unexpected error: %v", tt.level, err)
			}

			if logger == nil {
				t.Fatal("New returned a nil logger")
			}
		})
	}
}

func TestNewLogLevelFiltering(t *testing.T) {
	tests := []struct {
		name       string
		level      string
		checkLevel slog.Level
		expected   bool
	}{
		{
			name:       "debug allows debug",
			level:      "debug",
			checkLevel: slog.LevelDebug,
			expected:   true,
		},
		{
			name:       "info blocks debug",
			level:      "info",
			checkLevel: slog.LevelDebug,
			expected:   false,
		},
		{
			name:       "info allows info",
			level:      "info",
			checkLevel: slog.LevelInfo,
			expected:   true,
		},
		{
			name:       "warn blocks info",
			level:      "warn",
			checkLevel: slog.LevelInfo,
			expected:   false,
		},
		{
			name:       "error allows error",
			level:      "error",
			checkLevel: slog.LevelError,
			expected:   true,
		},
		{
			name:       "error blocks warn",
			level:      "error",
			checkLevel: slog.LevelWarn,
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := New(tt.level)

			if err != nil {
				t.Fatalf("New(%q) returned unexpected error: %v", tt.level, err)
			}

			if got := logger.Enabled(t.Context(), tt.checkLevel); got != tt.expected {
				t.Errorf(
					"logger.Enabled(%v) = %v, want %v",
					tt.checkLevel,
					got,
					tt.expected,
				)
			}
		})
	}
}
