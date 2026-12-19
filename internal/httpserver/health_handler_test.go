package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetHealth_Success(t *testing.T) {
	pingCalled := false

	healthChecker := &healthCheckerStub{
		pingContext: func(ctx context.Context) error {
			pingCalled = true
			return nil
		},
	}

	logger := slog.New(slog.NewTextHandler(
		&strings.Builder{},
		nil,
	))

	server := NewServer(nil, healthChecker, logger, 5*time.Second)

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if !pingCalled {
		t.Fatal("expected PingContext to be called")
	}

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			responseRecorder.Code,
		)
	}

	var response HealthResponse

	if err := json.NewDecoder(responseRecorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Status != "ok" {
		t.Errorf("expected status %q, got %q", "ok", response.Status)
	}

	if response.Database != "ok" {
		t.Errorf("expected database %q, got %q", "ok", response.Database)
	}

	if _, err := time.Parse(time.RFC3339, response.Time.Format(time.RFC3339)); err != nil {
		t.Errorf("expected a valid RFC3339 timestamp, got %v", err)
	}
}

func TestGetHealth_DatabaseUnavailable(t *testing.T) {
	healthChecker := &healthCheckerStub{
		pingContext: func(ctx context.Context) error {
			return errors.New("database connection failed")
		},
	}

	logger := slog.New(slog.NewTextHandler(
		&strings.Builder{},
		nil,
	))

	server := NewServer(nil, healthChecker, logger, 5*time.Second)

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusServiceUnavailable {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusServiceUnavailable,
			responseRecorder.Code,
		)
	}

	var response ErrorResponse

	if err := json.NewDecoder(responseRecorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if response.Code != "SERVICE_UNAVAILABLE" {
		t.Errorf(
			"expected error code %q, got %q",
			"SERVICE_UNAVAILABLE",
			response.Code,
		)
	}

	if response.RequestID == "" {
		t.Error("expected a non-empty request ID")
	}

	if response.Details == nil {
		t.Error("expected details to be a non-nil array")
	}
}
