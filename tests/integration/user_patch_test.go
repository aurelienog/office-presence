package integration

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestPatchUser(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	userID := registerUserForPatch(
		t,
		app,
		"patch.user",
		"patch@example.com",
	)

	body := `{"displayName":"Updated Display Name"}`

	response := sendPatchRequest(
		t,
		app,
		userID,
		body,
		"application/merge-patch+json",
	)
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("HTTP status = %d, want %d", response.StatusCode, http.StatusOK)
	}

	var user integrationUser
	if err := json.NewDecoder(response.Body).Decode(&user); err != nil {
		t.Fatalf("decode patch response: %v", err)
	}

	if user.ID != userID {
		t.Errorf("ID = %q, want %q", user.ID, userID)
	}
	if user.Username != "patch.user" {
		t.Errorf("username = %q, want patch.user", user.Username)
	}
	if user.Email != "patch@example.com" {
		t.Errorf("email = %q, want patch@example.com", user.Email)
	}
	if user.DisplayName != "Updated Display Name" {
		t.Errorf("displayName = %q, want Updated Display Name", user.DisplayName)
	}
	if user.RegisteredAt == "" || user.UpdatedAt == "" {
		t.Error("registeredAt and updatedAt must be present")
	}
}

func TestPatchUserErrorResponses(t *testing.T) {
	tests := []struct {
		name          string
		userID        string
		body          string
		contentType   string
		wantStatus    int
		wantErrorCode string
	}{
		{
			name:          "invalid UUID",
			userID:        "not-a-uuid",
			body:          `{"displayName":"Updated"}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: "INVALID_REQUEST",
		},
		{
			name:          "invalid JSON",
			userID:        "valid",
			body:          `{"displayName":`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: "INVALID_REQUEST",
		},
		{
			name:          "empty patch",
			userID:        "valid",
			body:          `{}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: "INVALID_REQUEST",
		},
		{
			name:          "unsupported content type",
			userID:        "valid",
			body:          `{"displayName":"Updated"}`,
			contentType:   "text/plain",
			wantStatus:    http.StatusUnsupportedMediaType,
			wantErrorCode: "UNSUPPORTED_MEDIA_TYPE",
		},
		{
			name:          "invalid user data",
			userID:        "valid",
			body:          `{"username":"ab"}`,
			contentType:   "application/json",
			wantStatus:    http.StatusUnprocessableEntity,
			wantErrorCode: "VALIDATION_ERROR",
		},
		{
			name:          "user not found",
			userID:        "00000000-0000-4000-8000-000000000001",
			body:          `{"displayName":"Updated"}`,
			contentType:   "application/json",
			wantStatus:    http.StatusNotFound,
			wantErrorCode: "USER_NOT_FOUND",
		},
		{
			name:          "unknown field",
			userID:        "valid",
			body:          `{"unknownField":"value"}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: "INVALID_REQUEST",
		},
		{
			name:          "null field",
			userID:        "valid",
			body:          `{"displayName":null}`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: "INVALID_REQUEST",
		},
		{
			name:          "non-object JSON",
			userID:        "valid",
			body:          `["displayName"]`,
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
				userID = registerUserForPatch(
					t,
					app,
					"original.user",
					"original@example.com",
				)
			}

			response := sendPatchRequest(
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

func TestPatchUserRejectsDuplicateUsername(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	userID := registerUserForPatch(
		t,
		app,
		"first.user",
		"first@example.com",
	)

	registerUserForPatch(
		t,
		app,
		"second.user",
		"second@example.com",
	)

	body := `{"username":"second.user"}`

	response := sendPatchRequest(
		t,
		app,
		userID,
		body,
		"application/json",
	)
	defer response.Body.Close()

	assertAPIErrorResponse(
		t,
		response,
		http.StatusConflict,
		"USER_CONFLICT",
	)
}

func TestPatchUserAcceptsApplicationJSON(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	userID := registerUserForPatch(
		t,
		app,
		"json.patch",
		"json.patch@example.com",
	)

	response := sendPatchRequest(
		t,
		app,
		userID,
		`{"displayName":"Updated"}`,
		"application/json",
	)
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("HTTP status = %d, want %d", response.StatusCode, http.StatusOK)
	}
}

func registerUserForPatch(
	t *testing.T,
	app *testApp,
	username string,
	email string,
) string {
	t.Helper()

	body := `{"username":"` + username +
		`","email":"` + email +
		`","displayName":"Original User"}`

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

func sendPatchRequest(
	t *testing.T,
	app *testApp,
	userID string,
	body string,
	contentType string,
) *http.Response {
	t.Helper()

	request, err := http.NewRequest(
		http.MethodPatch,
		app.server.URL+"/users/"+userID,
		strings.NewReader(body),
	)
	if err != nil {
		t.Fatalf("create patch request: %v", err)
	}

	request.Header.Set("Content-Type", contentType)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send patch request: %v", err)
	}

	return response
}
