package integration

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aurelienog/office-presence/internal/httpserver"
	"github.com/aurelienog/office-presence/internal/repository/sqlite"
	"github.com/aurelienog/office-presence/internal/service"
)

type unavailableHealthChecker struct{}

func (unavailableHealthChecker) PingContext(_ context.Context) error {
	return errors.New("simulated persistence failure")
}

func TestHealthAvailable(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	response, err := http.Get(app.server.URL + "/health")
	if err != nil {
		t.Fatalf("send health request: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("HTTP status = %d, want %d", response.StatusCode, http.StatusOK)
	}

	var health struct {
		Status   string `json:"status"`
		Database string `json:"database"`
		Time     string `json:"time"`
	}

	if err := json.NewDecoder(response.Body).Decode(&health); err != nil {
		t.Fatalf("decode health response: %v", err)
	}

	if health.Status != "ok" {
		t.Errorf("status = %q, want ok", health.Status)
	}
	if health.Database != "ok" {
		t.Errorf("database = %q, want ok", health.Database)
	}
	if health.Time == "" {
		t.Error("health response time must not be empty")
	}
}

func TestHealthPersistenceUnavailable(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	userService := service.NewUserService(
		sqlite.NewUserRepository(app.db),
	)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	apiServer := httpserver.NewServer(
		userService,
		unavailableHealthChecker{},
		logger,
		5*time.Second,
	)

	server := httptest.NewServer(apiServer.Handler())
	defer server.Close()

	response, err := http.Get(server.URL + "/health")
	if err != nil {
		t.Fatalf("send health request: %v", err)
	}
	defer response.Body.Close()

	assertAPIErrorResponse(
		t,
		response,
		http.StatusServiceUnavailable,
		"SERVICE_UNAVAILABLE",
	)
}
