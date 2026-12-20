package integration

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestDeleteUser(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	userID := registerUserForDelete(
		t,
		app,
		"delete.user",
		"delete@example.com",
	)

	response := sendDeleteRequest(t, app, userID)
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		t.Fatalf(
			"HTTP status = %d, want %d",
			response.StatusCode,
			http.StatusNoContent,
		)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read DELETE response: %v", err)
	}
	if len(body) != 0 {
		t.Errorf("DELETE response body = %q, want empty", body)
	}

	// Verify that the user no longer exists.
	getRequest, err := http.NewRequest(
		http.MethodGet,
		app.server.URL+"/users/"+userID,
		nil,
	)
	if err != nil {
		t.Fatalf("create GET request: %v", err)
	}

	getResponse, err := http.DefaultClient.Do(getRequest)
	if err != nil {
		t.Fatalf("send GET request: %v", err)
	}
	defer getResponse.Body.Close()

	if getResponse.StatusCode != http.StatusNotFound {
		t.Errorf(
			"GET after DELETE status = %d, want %d",
			getResponse.StatusCode,
			http.StatusNotFound,
		)
	}
}

func TestDeleteUserErrorResponses(t *testing.T) {
	tests := []struct {
		name          string
		userID        string
		wantStatus    int
		wantErrorCode string
	}{
		{
			name:          "invalid UUID",
			userID:        "not-a-uuid",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: "INVALID_REQUEST",
		},
		{
			name:          "user not found",
			userID:        "00000000-0000-4000-8000-000000000001",
			wantStatus:    http.StatusNotFound,
			wantErrorCode: "USER_NOT_FOUND",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp(t, t.TempDir()+"/users.db")

			response := sendDeleteRequest(t, app, tt.userID)
			defer response.Body.Close()

			assertAPIErrorResponse(
				t,
				response,
				tt.wantStatus,
				tt.wantErrorCode,
			)
		})
	}
}

func registerUserForDelete(
	t *testing.T,
	app *testApp,
	username string,
	email string,
) string {
	t.Helper()

	body := `{"username":"` + username +
		`","email":"` + email +
		`","displayName":"User To Delete"}`

	response := sendRegistrationRequest(
		t,
		app,
		body,
		"application/json",
	)
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf(
			"registration status = %d, want %d",
			response.StatusCode,
			http.StatusCreated,
		)
	}

	var user integrationUser
	if err := json.NewDecoder(response.Body).Decode(&user); err != nil {
		t.Fatalf("decode registration response: %v", err)
	}

	return user.ID
}

func sendDeleteRequest(
	t *testing.T,
	app *testApp,
	userID string,
) *http.Response {
	t.Helper()

	request, err := http.NewRequest(
		http.MethodDelete,
		app.server.URL+"/users/"+userID,
		nil,
	)
	if err != nil {
		t.Fatalf("create DELETE request: %v", err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send DELETE request: %v", err)
	}

	return response
}
