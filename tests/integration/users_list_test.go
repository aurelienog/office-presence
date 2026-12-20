package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

type integrationUserList struct {
	Items  []json.RawMessage `json:"items"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
	Total  int               `json:"total"`
}

func TestListUsersEmpty(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	response := sendUsersRequest(t, app, http.MethodGet, "/users")
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("HTTP status = %d, want %d",
			response.StatusCode, http.StatusOK)
	}

	var result integrationUserList
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode users response: %v", err)
	}

	if result.Total != 0 {
		t.Errorf("total = %d, want 0", result.Total)
	}
	if len(result.Items) != 0 {
		t.Errorf("items length = %d, want 0", len(result.Items))
	}
	if result.Limit != 20 {
		t.Errorf("limit = %d, want 20", result.Limit)
	}
	if result.Offset != 0 {
		t.Errorf("offset = %d, want 0", result.Offset)
	}
}

func TestListUsersPagination(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	registerTestUsers(t, app, 3)

	response := sendUsersRequest(t, app, http.MethodGet, "/users?limit=2&offset=1")
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("HTTP status = %d, want %d",
			response.StatusCode, http.StatusOK)
	}

	var result integrationUserList
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode users response: %v", err)
	}

	if result.Total != 3 {
		t.Errorf("total = %d, want 3", result.Total)
	}
	if len(result.Items) != 2 {
		t.Errorf("items length = %d, want 2", len(result.Items))
	}
	if result.Limit != 2 {
		t.Errorf("limit = %d, want 2", result.Limit)
	}
	if result.Offset != 1 {
		t.Errorf("offset = %d, want 1", result.Offset)
	}
}

func TestListUsersInvalidParameters(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{name: "zero limit", query: "?limit=0"},
		{name: "limit above maximum", query: "?limit=101"},
		{name: "non-numeric limit", query: "?limit=abc"},
		{name: "negative offset", query: "?offset=-1"},
		{name: "non-numeric offset", query: "?offset=abc"},
		{name: "duplicate limit", query: "?limit=1&limit=2"},
		{name: "duplicate offset", query: "?offset=0&offset=1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp(t, t.TempDir()+"/users.db")

			response := sendUsersRequest(
				t,
				app,
				http.MethodGet,
				"/users"+tt.query,
			)
			defer response.Body.Close()

			assertAPIErrorResponse(
				t,
				response,
				http.StatusBadRequest,
				"INVALID_REQUEST",
			)
		})
	}
}

func TestHeadUsers(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	registerTestUsers(t, app, 2)

	response := sendUsersRequest(t, app, http.MethodHead, "/users")
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("HTTP status = %d, want %d",
			response.StatusCode, http.StatusOK)
	}

	if got := response.Header.Get("X-Total-Count"); got != "2" {
		t.Errorf("X-Total-Count = %q, want %q", got, "2")
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read HEAD response body: %v", err)
	}
	if len(body) != 0 {
		t.Errorf("HEAD response body = %q, want empty", body)
	}
}

func TestOptionsUsers(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	response := sendUsersRequest(t, app, http.MethodOptions, "/users")
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("HTTP status = %d, want %d",
			response.StatusCode, http.StatusNoContent)
	}

	if got := response.Header.Get("Allow"); got != "GET, HEAD, OPTIONS" {
		t.Errorf("Allow = %q, want %q", got, "GET, HEAD, OPTIONS")
	}
}

func registerTestUsers(t *testing.T, app *testApp, count int) {
	t.Helper()

	for i := 0; i < count; i++ {
		body := fmt.Sprintf(
			`{"username":"list.user%d","email":"list.user%d@example.com","displayName":"List User %d"}`,
			i, i, i,
		)

		response := sendRegistrationRequest(
			t,
			app,
			body,
			"application/json",
		)

		if response.StatusCode != http.StatusCreated {
			response.Body.Close()
			t.Fatalf("register test user %d: HTTP status = %d, want %d",
				i, response.StatusCode, http.StatusCreated)
		}

		response.Body.Close()
	}
}

func sendUsersRequest(
	t *testing.T,
	app *testApp,
	method string,
	path string,
) *http.Response {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)

	request, err := http.NewRequestWithContext(
		ctx,
		method,
		app.server.URL+path,
		nil,
	)
	if err != nil {
		t.Fatalf("create users request: %v", err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send users request: %v", err)
	}

	return response
}
