package integration

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestReplaceUser(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	userID := registerUserForReplace(t, app, "replace.user", "replace@example.com")

	body := `{
		"username":"replaced.user",
		"email":"replaced@example.com",
		"displayName":"Replaced User"
	}`

	response := sendReplaceRequest(t, app, userID, body, "application/json")
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("HTTP status = %d, want %d", response.StatusCode, http.StatusOK)
	}

	var user integrationUser
	if err := json.NewDecoder(response.Body).Decode(&user); err != nil {
		t.Fatalf("decode replacement response: %v", err)
	}

	if user.ID != userID {
		t.Errorf("ID = %q, want %q", user.ID, userID)
	}
	if user.Username != "replaced.user" {
		t.Errorf("username = %q, want replaced.user", user.Username)
	}
	if user.Email != "replaced@example.com" {
		t.Errorf("email = %q, want replaced@example.com", user.Email)
	}
	if user.DisplayName != "Replaced User" {
		t.Errorf("displayName = %q, want Replaced User", user.DisplayName)
	}
	if user.RegisteredAt == "" || user.UpdatedAt == "" {
		t.Error("registeredAt and updatedAt must be present")
	}
}

func TestReplaceUserErrorResponses(t *testing.T) {
	tests := []struct {
		name          string
		userID        string
		body          string
		contentType   string
		wantStatus    int
		wantErrorCode string
	}{
		{
			name:          "invalid JSON",
			userID:        "valid",
			body:          `{"username":`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: "INVALID_REQUEST",
		},
		{
			name:          "unsupported content type",
			userID:        "valid",
			body:          `{}`,
			contentType:   "text/plain",
			wantStatus:    http.StatusUnsupportedMediaType,
			wantErrorCode: "UNSUPPORTED_MEDIA_TYPE",
		},
		{
			name:          "invalid user data",
			userID:        "valid",
			body:          `{"username":"ab","email":"invalid","displayName":"Test User"}`,
			contentType:   "application/json",
			wantStatus:    http.StatusUnprocessableEntity,
			wantErrorCode: "VALIDATION_ERROR",
		},
		{
			name:          "user not found",
			userID:        "00000000-0000-4000-8000-000000000001",
			body:          `{"username":"updated.user","email":"updated@example.com","displayName":"Updated User"}`,
			contentType:   "application/json",
			wantStatus:    http.StatusNotFound,
			wantErrorCode: "USER_NOT_FOUND",
		},
		{
			name:          "invalid UUID",
			userID:        "not-a-uuid",
			body:          `{"username":"updated.user","email":"updated@example.com","displayName":"Updated User"}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: "INVALID_REQUEST",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp(t, t.TempDir()+"/users.db")

			userID := tt.userID
			if userID == "valid" {
				userID = registerUserForReplace(
					t,
					app,
					"original.user",
					"original@example.com",
				)
			}

			response := sendReplaceRequest(
				t,
				app,
				userID,
				tt.body,
				tt.contentType,
			)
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

func TestReplaceUserRejectsDuplicateUsername(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	userID := registerUserForReplace(t, app, "first.user", "first@example.com")
	registerUserForReplace(t, app, "second.user", "second@example.com")

	body := `{
		"username":"second.user",
		"email":"replacement@example.com",
		"displayName":"Replacement User"
	}`

	response := sendReplaceRequest(t, app, userID, body, "application/json")
	defer response.Body.Close()

	assertAPIErrorResponse(
		t,
		response,
		http.StatusConflict,
		"USER_CONFLICT",
	)
}

func registerUserForReplace(
	t *testing.T,
	app *testApp,
	username string,
	email string,
) string {
	t.Helper()

	body := `{"username":"` + username + `","email":"` + email + `","displayName":"Original User"}`

	response := sendRegistrationRequest(t, app, body, "application/json")
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("registration status = %d, want %d",
			response.StatusCode, http.StatusCreated)
	}

	var user integrationUser
	if err := json.NewDecoder(response.Body).Decode(&user); err != nil {
		t.Fatalf("decode registration response: %v", err)
	}

	return user.ID
}

func sendReplaceRequest(
	t *testing.T,
	app *testApp,
	userID string,
	body string,
	contentType string,
) *http.Response {
	t.Helper()

	request, err := http.NewRequest(
		http.MethodPut,
		app.server.URL+"/users/"+userID,
		strings.NewReader(body),
	)
	if err != nil {
		t.Fatalf("create replace request: %v", err)
	}

	request.Header.Set("Content-Type", contentType)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send replace request: %v", err)
	}

	return response
}
