package integration

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/aurelienog/office-presence/internal/httpserver"
	"github.com/aurelienog/office-presence/internal/repository/sqlite"
	"github.com/aurelienog/office-presence/internal/service"
	"github.com/aurelienog/office-presence/pkg/apiclient"
)

type testApp struct {
	db        *sql.DB
	server    *httptest.Server
	client    *apiclient.Client
	closeOnce sync.Once
}

func newTestApp(t *testing.T, databasePath string) *testApp {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := sqlite.Open(ctx, databasePath)
	if err != nil {
		t.Fatalf("open SQLite database: %v", err)
	}

	repository := sqlite.NewUserRepository(db)
	userService := service.NewUserService(repository)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	apiServer := httpserver.NewServer(userService, db, logger, 5*time.Second)

	server := httptest.NewServer(apiServer.Handler())

	app := &testApp{
		db:     db,
		server: server,
		client: apiclient.NewClient(server.URL),
	}

	t.Cleanup(app.close)
	return app
}

func (app *testApp) close() {
	app.closeOnce.Do(func() {
		app.server.Close()
		_ = app.db.Close()
	})
}
