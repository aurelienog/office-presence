package integration

import (
	"encoding/json"
	"net/http"
	"testing"
)

type integrationUser struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	DisplayName  string `json:"displayName"`
	RegisteredAt string `json:"registeredAt"`
	UpdatedAt    string `json:"updatedAt"`
}

func TestGetUserByID(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	registrationBody := `{
		"username":"get.user",
		"email":"get.user@example.com",
		"displayName":"Get User"
	}`

	registrationResponse := sendRegistrationRequest(
		t,
		app,
		registrationBody,
		"application/json",
	)
	defer registrationResponse.Body.Close()

	if registrationResponse.StatusCode != http.StatusCreated {
		t.Fatalf("registration status = %d, want %d",
			registrationResponse.StatusCode, http.StatusCreated)
	}

	var registeredUser integrationUser
	if err := json.NewDecoder(registrationResponse.Body).Decode(&registeredUser); err != nil {
		t.Fatalf("decode registration response: %v", err)
	}

	response := sendUsersRequest(
		t,
		app,
		http.MethodGet,
		"/users/"+registeredUser.ID,
	)
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("HTTP status = %d, want %d",
			response.StatusCode, http.StatusOK)
	}

	var retrievedUser integrationUser
	if err := json.NewDecoder(response.Body).Decode(&retrievedUser); err != nil {
		t.Fatalf("decode user response: %v", err)
	}

	if retrievedUser.ID != registeredUser.ID {
		t.Errorf("ID = %q, want %q", retrievedUser.ID, registeredUser.ID)
	}
	if retrievedUser.Username != registeredUser.Username {
		t.Errorf("username = %q, want %q",
			retrievedUser.Username, registeredUser.Username)
	}
	if retrievedUser.Email != registeredUser.Email {
		t.Errorf("email = %q, want %q",
			retrievedUser.Email, registeredUser.Email)
	}
	if retrievedUser.DisplayName != registeredUser.DisplayName {
		t.Errorf("displayName = %q, want %q",
			retrievedUser.DisplayName, registeredUser.DisplayName)
	}
	if retrievedUser.RegisteredAt == "" {
		t.Error("registeredAt is empty")
	}
	if retrievedUser.UpdatedAt == "" {
		t.Error("updatedAt is empty")
	}
}

func TestGetUserByIDNotFound(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	response := sendUsersRequest(
		t,
		app,
		http.MethodGet,
		"/users/00000000-0000-4000-8000-000000000001",
	)
	defer response.Body.Close()

	assertAPIErrorResponse(
		t,
		response,
		http.StatusNotFound,
		"USER_NOT_FOUND",
	)
}

func TestGetUserByIDInvalidUUID(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	response := sendUsersRequest(
		t,
		app,
		http.MethodGet,
		"/users/not-a-uuid",
	)
	defer response.Body.Close()

	assertAPIErrorResponse(
		t,
		response,
		http.StatusBadRequest,
		"INVALID_REQUEST",
	)
}
