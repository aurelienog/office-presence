package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testUserJSON = `{
	"id": "550e8400-e29b-41d4-a716-446655440000",
	"username": "john.doe",
	"email": "john.doe@example.com",
	"displayName": "John Doe",
	"registeredAt": "2026-01-01T10:00:00Z",
	"updatedAt": "2026-01-01T10:00:00Z"
}`

func TestRegister(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected method POST, got %s", r.Method)
		}

		if r.URL.Path != "/registrations" {
			t.Errorf("expected path /registrations, got %s", r.URL.Path)
		}

		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", got)
		}

		var request RegisterUserRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request body: %v", err)
		}

		if request.Username != "john.doe" {
			t.Errorf("unexpected username: %s", request.Username)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(testUserJSON))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	user, err := client.Register(context.Background(), RegisterUserRequest{
		Username:    "john.doe",
		Email:       "john.doe@example.com",
		DisplayName: "John Doe",
	})
	if err != nil {
		t.Fatalf("Register() returned error: %v", err)
	}

	if user.ID != "550e8400-e29b-41d4-a716-446655440000" {
		t.Errorf("unexpected user ID: %s", user.ID)
	}

	if user.Username != "john.doe" {
		t.Errorf("unexpected username: %s", user.Username)
	}
}

func TestList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}

		if r.URL.Path != "/users" {
			t.Errorf("expected /users, got %s", r.URL.Path)
		}

		if r.URL.Query().Get("limit") != "10" {
			t.Errorf("unexpected limit: %s", r.URL.Query().Get("limit"))
		}

		if r.URL.Query().Get("offset") != "5" {
			t.Errorf("unexpected offset: %s", r.URL.Query().Get("offset"))
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"items": [],
			"limit": 10,
			"offset": 5,
			"total": 0
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	result, err := client.List(context.Background(), 10, 5)
	if err != nil {
		t.Fatalf("List() returned error: %v", err)
	}

	if result.Limit != 10 || result.Offset != 5 || result.Total != 0 {
		t.Errorf("unexpected list response: %+v", result)
	}
}

func TestGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}

		if !strings.HasPrefix(r.URL.Path, "/users/") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(testUserJSON))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	user, err := client.Get(context.Background(), "550e8400-e29b-41d4-a716-446655440000")
	if err != nil {
		t.Fatalf("Get() returned error: %v", err)
	}

	if user.Username != "john.doe" {
		t.Errorf("unexpected username: %s", user.Username)
	}
}

func TestReplace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}

		var request ReplaceUserRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request body: %v", err)
		}

		if request.DisplayName != "Jane Doe" {
			t.Errorf("unexpected display name: %s", request.DisplayName)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(testUserJSON))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	_, err := client.Replace(context.Background(), "550e8400-e29b-41d4-a716-446655440000", ReplaceUserRequest{
		Username:    "jane.doe",
		Email:       "jane.doe@example.com",
		DisplayName: "Jane Doe",
	})
	if err != nil {
		t.Fatalf("Replace() returned error: %v", err)
	}
}

func TestPatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Errorf("expected PATCH, got %s", r.Method)
		}

		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request body: %v", err)
		}

		if len(request) != 1 || request["displayName"] != "Jane Doe" {
			t.Errorf("unexpected PATCH body: %+v", request)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(testUserJSON))
	}))
	defer server.Close()

	client := NewClient(server.URL)
	displayName := "Jane Doe"

	_, err := client.Patch(context.Background(), "550e8400-e29b-41d4-a716-446655440000", PatchUserRequest{
		DisplayName: &displayName,
	})
	if err != nil {
		t.Fatalf("Patch() returned error: %v", err)
	}
}

func TestDelete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(server.URL)

	if err := client.Delete(context.Background(), "550e8400-e29b-41d4-a716-446655440000"); err != nil {
		t.Fatalf("Delete() returned error: %v", err)
	}
}

func TestAPIError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantCode   string
		wantID     string
	}{
		{
			name:       "bad request",
			statusCode: http.StatusBadRequest,
			body: `{
				"code": "VALIDATION_ERROR",
				"message": "Invalid request",
				"requestId": "request-123",
				"details": []
			}`,
			wantCode: "VALIDATION_ERROR",
			wantID:   "request-123",
		},
		{
			name:       "not found",
			statusCode: http.StatusNotFound,
			body: `{
				"code": "NOT_FOUND",
				"message": "User not found",
				"requestId": "request-456",
				"details": []
			}`,
			wantCode: "NOT_FOUND",
			wantID:   "request-456",
		},
		{
			name:       "conflict",
			statusCode: http.StatusConflict,
			body: `{
				"code": "CONFLICT",
				"message": "User already exists",
				"requestId": "request-789",
				"details": []
			}`,
			wantCode: "CONFLICT",
			wantID:   "request-789",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := NewClient(server.URL)

			_, err := client.Get(context.Background(), "550e8400-e29b-41d4-a716-446655440000")
			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			var apiError *APIError
			if !errors.As(err, &apiError) {
				t.Fatalf("expected error wrapping *APIError, got %T: %v", err, err)
			}

			if apiError.StatusCode != tt.statusCode {
				t.Errorf("expected status %d, got %d", tt.statusCode, apiError.StatusCode)
			}

			if apiError.Code != tt.wantCode {
				t.Errorf("expected code %q, got %q", tt.wantCode, apiError.Code)
			}

			if apiError.RequestID != tt.wantID {
				t.Errorf("expected request ID %q, got %q", tt.wantID, apiError.RequestID)
			}

			if apiError.Error() == "" {
				t.Error("expected a non-empty error message")
			}
		})
	}
}

func TestAPIErrorWithInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("invalid JSON"))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	_, err := client.Get(context.Background(), "550e8400-e29b-41d4-a716-446655440000")
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !strings.Contains(err.Error(), "500") {
		t.Errorf("expected error to contain HTTP status 500, got %q", err.Error())
	}
}

func TestInvalidResponseJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{invalid JSON"))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	_, err := client.Get(context.Background(), "550e8400-e29b-41d4-a716-446655440000")
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !strings.Contains(err.Error(), "decode API response") {
		t.Errorf("expected JSON decoding error, got %q", err.Error())
	}
}

func TestPatchOmitsNilFieldsAndPreservesEmptyValues(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request body: %v", err)
			return
		}

		// Username is nil and must be omitted.
		if _, exists := request["username"]; exists {
			t.Error("expected username to be omitted")
		}

		// Email is present but empty and must be preserved.
		email, exists := request["email"]
		if !exists {
			t.Fatal("expected email to be present")
		}
		if email != "" {
			t.Errorf("expected empty email, got %v", email)
		}

		// DisplayName is present and must be preserved.
		if request["displayName"] != "Jane Doe" {
			t.Errorf("unexpected displayName: %v", request["displayName"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(testUserJSON))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	emptyEmail := ""
	displayName := "Jane Doe"

	_, err := client.Patch(context.Background(),
		"550e8400-e29b-41d4-a716-446655440000",
		PatchUserRequest{
			Email:       &emptyEmail,
			DisplayName: &displayName,
		},
	)
	if err != nil {
		t.Fatalf("Patch() returned error: %v", err)
	}
}
