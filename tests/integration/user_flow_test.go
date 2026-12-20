package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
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

func TestUserFlow(t *testing.T) {
	app := newTestApp(t, filepath.Join(t.TempDir(), "users.db"))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	assertHealthCheck(t, app)
	user := registerTestUser(t, ctx, app)

	assertUserCanBeRetrieved(t, ctx, app, user)
	assertDuplicateRegistrationIsRejected(t, ctx, app)
	assertUserCanBeListed(t, ctx, app, user)
	assertUserCanBeReplacedAndPatched(t, ctx, app, user)
	assertUsersEndpointSupportsHeadAndOptions(t, ctx, app)
	assertUserCanBeDeleted(t, ctx, app, user)
}

func TestUserPersistenceAcrossRestart(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "users.db")
	app := newTestApp(t, databasePath)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := app.client.Register(ctx, apiclient.RegisterUserRequest{
		Username:    "persistent.user",
		Email:       "persistent.user@example.com",
		DisplayName: "Persistent User",
	})
	if err != nil {
		t.Fatalf("register user: %v", err)
	}

	// Simulate an application restart.
	app.close()

	restartedApp := newTestApp(t, databasePath)
	persistedUser, err := restartedApp.client.Get(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user after restart: %v", err)
	}

	if persistedUser.ID != user.ID {
		t.Fatalf("persisted user ID = %q, want %q",
			persistedUser.ID, user.ID)
	}
	if persistedUser.Username != user.Username {
		t.Fatalf("persisted username = %q, want %q",
			persistedUser.Username, user.Username)
	}
	if persistedUser.Email != user.Email {
		t.Fatalf("persisted email = %q, want %q",
			persistedUser.Email, user.Email)
	}
}

func assertHealthCheck(t *testing.T, app *testApp) {
	t.Helper()

	response, err := http.Get(app.server.URL + "/health")
	if err != nil {
		t.Fatalf("health request: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d, want %d",
			response.StatusCode, http.StatusOK)
	}
}

func registerTestUser(
	t *testing.T,
	ctx context.Context,
	app *testApp,
) apiclient.User {
	t.Helper()

	registration := apiclient.RegisterUserRequest{
		Username:    "integration.user",
		Email:       "integration.user@example.com",
		DisplayName: "Integration User",
	}

	body, err := json.Marshal(registration)
	if err != nil {
		t.Fatalf("marshal registration: %v", err)
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		app.server.URL+"/registrations",
		bytes.NewReader(body),
	)
	if err != nil {
		t.Fatalf("create registration request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("registration request: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("registration status = %d, want %d",
			response.StatusCode, http.StatusCreated)
	}

	var user apiclient.User
	if err := json.NewDecoder(response.Body).Decode(&user); err != nil {
		t.Fatalf("decode registration response: %v", err)
	}

	if user.ID == "" {
		t.Fatal("registration returned an empty user ID")
	}
	if user.Username != registration.Username {
		t.Fatalf("username = %q, want %q",
			user.Username, registration.Username)
	}

	location := response.Header.Get("Location")
	if location == "" || !strings.HasSuffix(location, user.ID) {
		t.Fatalf("unexpected Location header: %q", location)
	}

	return user
}

func assertUserCanBeRetrieved(
	t *testing.T,
	ctx context.Context,
	app *testApp,
	user apiclient.User,
) {
	t.Helper()

	got, err := app.client.Get(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if got.ID != user.ID {
		t.Fatalf("got user ID %q, want %q", got.ID, user.ID)
	}
}

func assertDuplicateRegistrationIsRejected(
	t *testing.T,
	ctx context.Context,
	app *testApp,
) {
	t.Helper()

	_, err := app.client.Register(ctx, apiclient.RegisterUserRequest{
		Username:    "integration.user",
		Email:       "integration.user@example.com",
		DisplayName: "Integration User",
	})
	assertAPIErrorStatus(t, err, http.StatusConflict)
}

func assertUserCanBeListed(
	t *testing.T,
	ctx context.Context,
	app *testApp,
	user apiclient.User,
) {
	t.Helper()

	list, err := app.client.List(ctx, 20, 0)
	if err != nil {
		t.Fatalf("list users: %v", err)
	}
	if list.Total != 1 {
		t.Fatalf("total users = %d, want 1", list.Total)
	}
	if len(list.Items) != 1 || list.Items[0].ID != user.ID {
		t.Fatalf("unexpected list response: %+v", list)
	}
}

func assertUserCanBeReplacedAndPatched(
	t *testing.T,
	ctx context.Context,
	app *testApp,
	user apiclient.User,
) {
	t.Helper()

	replacement := apiclient.ReplaceUserRequest{
		Username:    "integration.replaced",
		Email:       "replaced@example.com",
		DisplayName: "Replaced User",
	}

	replaced, err := app.client.Replace(ctx, user.ID, replacement)
	if err != nil {
		t.Fatalf("replace user: %v", err)
	}
	if replaced.DisplayName != replacement.DisplayName {
		t.Fatalf("display name after replace = %q, want %q",
			replaced.DisplayName, replacement.DisplayName)
	}

	newDisplayName := "Patched User"
	patched, err := app.client.Patch(ctx, user.ID, apiclient.PatchUserRequest{
		DisplayName: &newDisplayName,
	})
	if err != nil {
		t.Fatalf("patch user: %v", err)
	}
	if patched.DisplayName != newDisplayName {
		t.Fatalf("display name after patch = %q, want %q",
			patched.DisplayName, newDisplayName)
	}
	if patched.Username != replacement.Username {
		t.Fatalf("patch unexpectedly changed username: %q",
			patched.Username)
	}
}

func assertUsersEndpointSupportsHeadAndOptions(
	t *testing.T,
	ctx context.Context,
	app *testApp,
) {
	t.Helper()

	headRequest, err := http.NewRequestWithContext(
		ctx, http.MethodHead, app.server.URL+"/users", nil,
	)
	if err != nil {
		t.Fatalf("create HEAD request: %v", err)
	}

	headResponse, err := http.DefaultClient.Do(headRequest)
	if err != nil {
		t.Fatalf("HEAD users request: %v", err)
	}

	headBody, readErr := io.ReadAll(headResponse.Body)
	headResponse.Body.Close()

	if readErr != nil {
		t.Fatalf("read HEAD response: %v", readErr)
	}
	if headResponse.StatusCode != http.StatusOK {
		t.Fatalf("HEAD status = %d, want %d",
			headResponse.StatusCode, http.StatusOK)
	}
	if headResponse.Header.Get("X-Total-Count") != "1" {
		t.Fatalf("X-Total-Count = %q, want 1",
			headResponse.Header.Get("X-Total-Count"))
	}
	if len(headBody) != 0 {
		t.Fatalf("HEAD response unexpectedly has a body: %q", headBody)
	}

	optionsRequest, err := http.NewRequestWithContext(
		ctx, http.MethodOptions, app.server.URL+"/users", nil,
	)
	if err != nil {
		t.Fatalf("create OPTIONS request: %v", err)
	}

	optionsResponse, err := http.DefaultClient.Do(optionsRequest)
	if err != nil {
		t.Fatalf("OPTIONS users request: %v", err)
	}
	optionsResponse.Body.Close()

	if optionsResponse.StatusCode != http.StatusNoContent {
		t.Fatalf("OPTIONS status = %d, want %d",
			optionsResponse.StatusCode, http.StatusNoContent)
	}
	if optionsResponse.Header.Get("Allow") != "GET, HEAD, OPTIONS" {
		t.Fatalf("Allow header = %q, want %q",
			optionsResponse.Header.Get("Allow"), "GET, HEAD, OPTIONS")
	}
}

func assertUserCanBeDeleted(
	t *testing.T,
	ctx context.Context,
	app *testApp,
	user apiclient.User,
) {
	t.Helper()

	if err := app.client.Delete(ctx, user.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}

	_, err := app.client.Get(ctx, user.ID)
	assertAPIErrorStatus(t, err, http.StatusNotFound)
}

func assertAPIErrorStatus(t *testing.T, err error, wantStatus int) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected API error with status %d, got nil", wantStatus)
	}

	var apiErr *apiclient.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *apiclient.APIError, got %T: %v", err, err)
	}

	if apiErr.StatusCode != wantStatus {
		t.Fatalf("API error status = %d, want %d: %v",
			apiErr.StatusCode, wantStatus, err)
	}
}
