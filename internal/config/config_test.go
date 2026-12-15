package config

import (
	"os"
	"testing"
	"time"
)

func unsetConfigEnv(t *testing.T) {
	t.Helper()

	envVars := []string{
		"SERVER_PORT",
		"LOG_LEVEL",
		"REQUEST_TIMEOUT",
		"DATABASE_DRIVER",
		"DATABASE_URL",
	}

	for _, key := range envVars {
		oldValue, existed := os.LookupEnv(key)

		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}

		t.Cleanup(func() {
			if existed {
				if err := os.Setenv(key, oldValue); err != nil {
					t.Errorf("restore %s: %v", key, err)
				}
			} else {
				if err := os.Unsetenv(key); err != nil {
					t.Errorf("restore %s: %v", key, err)
				}
			}
		})
	}
}

func setDefaultConfigEnv(t *testing.T) {
	t.Helper()

	envVars := map[string]string{
		"SERVER_PORT":     "8080",
		"LOG_LEVEL":       "info",
		"REQUEST_TIMEOUT": "5s",
		"DATABASE_DRIVER": "sqlite",
		"DATABASE_URL":    "./data/users.db",
	}

	for key, value := range envVars {
		t.Setenv(key, value)
	}
}

func TestLoadDefaults(t *testing.T) {
	unsetConfigEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	if cfg.ServerPort != 8080 {
		t.Errorf("ServerPort = %d, want 8080", cfg.ServerPort)
	}

	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "info")
	}

	if cfg.RequestTimeout != 5*time.Second {
		t.Errorf("RequestTimeout = %v, want 5s", cfg.RequestTimeout)
	}

	if cfg.DatabaseDriver != "sqlite" {
		t.Errorf("DatabaseDriver = %q, want %q", cfg.DatabaseDriver, "sqlite")
	}

	if cfg.DatabaseURL != "./data/users.db" {
		t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, "./data/users.db")
	}
}

func TestLoadValidConfiguration(t *testing.T) {
	setDefaultConfigEnv(t)

	t.Setenv("SERVER_PORT", "9090")
	t.Setenv("LOG_LEVEL", "DEBUG")
	t.Setenv("REQUEST_TIMEOUT", "10s")
	t.Setenv("DATABASE_URL", "./test/users.db")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	if cfg.ServerPort != 9090 {
		t.Errorf("ServerPort = %d, want 9090", cfg.ServerPort)
	}

	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "debug")
	}

	if cfg.RequestTimeout != 10*time.Second {
		t.Errorf("RequestTimeout = %v, want 10s", cfg.RequestTimeout)
	}

	if cfg.DatabaseURL != "./test/users.db" {
		t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, "./test/users.db")
	}
}

func TestLoadInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{"non-numeric port", "SERVER_PORT", "abc"},
		{"port below range", "SERVER_PORT", "0"},
		{"port above range", "SERVER_PORT", "65536"},
		{"invalid log level", "LOG_LEVEL", "trace"},
		{"invalid timeout", "REQUEST_TIMEOUT", "abc"},
		{"zero timeout", "REQUEST_TIMEOUT", "0s"},
		{"negative timeout", "REQUEST_TIMEOUT", "-1s"},
		{"unsupported database driver", "DATABASE_DRIVER", "postgres"},
		{"empty database URL", "DATABASE_URL", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setDefaultConfigEnv(t)
			t.Setenv(tt.key, tt.value)

			_, err := Load()
			if err == nil {
				t.Fatal("Load() expected an error, got nil")
			}
		})
	}
}
