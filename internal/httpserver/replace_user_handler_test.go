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

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/service"
)

const testUserID = "550e8400-e29b-41d4-a716-446655440000"

const replaceUserRequestBody = `{
	"username": "alice-updated",
	"email": "alice.updated@example.com",
	"displayName": "Alice Updated"
}`

func executeReplaceUserRequest(
	t *testing.T,
	userService *userServiceStub,
	userID string,
	contentType string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(&strings.Builder{}, nil))
	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodPut,
		"/users/"+userID,
		strings.NewReader(body),
	)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}

	responseRecorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(responseRecorder, request)

	return responseRecorder
}

func TestReplaceUser_Success(t *testing.T) {
	registeredAt := time.Date(
		2026, time.December, 18, 10, 0, 0, 0, time.UTC,
	)
	updatedAt := registeredAt.Add(time.Hour)

	expectedUser := domain.User{
		ID:           testUserID,
		Username:     "alice-updated",
		Email:        "alice.updated@example.com",
		DisplayName:  "Alice Updated",
		RegisteredAt: registeredAt,
		UpdatedAt:    updatedAt,
	}

	userService := &userServiceStub{
		replace: func(
			ctx context.Context,
			userID string,
			input service.ReplaceUserInput,
		) (domain.User, error) {
			if userID != testUserID {
				t.Errorf("expected user ID %q, got %q", testUserID, userID)
			}
			if input.Username != expectedUser.Username {
				t.Errorf("expected username %q, got %q", expectedUser.Username, input.Username)
			}
			if input.Email != expectedUser.Email {
				t.Errorf("expected email %q, got %q", expectedUser.Email, input.Email)
			}
			if input.DisplayName != expectedUser.DisplayName {
				t.Errorf("expected display name %q, got %q", expectedUser.DisplayName, input.DisplayName)
			}

			return expectedUser, nil
		},
	}

	responseRecorder := executeReplaceUserRequest(
		t,
		userService,
		testUserID,
		"application/json",
		replaceUserRequestBody,
	)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status 200, got %d: %s",
			responseRecorder.Code,
			responseRecorder.Body.String(),
		)
	}

	var actualUser UserResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&actualUser); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if actualUser.ID != expectedUser.ID ||
		actualUser.Username != expectedUser.Username ||
		actualUser.Email != expectedUser.Email ||
		actualUser.DisplayName != expectedUser.DisplayName ||
		!actualUser.RegisteredAt.Equal(expectedUser.RegisteredAt) ||
		!actualUser.UpdatedAt.Equal(expectedUser.UpdatedAt) {
		t.Errorf("unexpected user response: %+v", actualUser)
	}
}

func TestReplaceUser_InvalidUUID(t *testing.T) {
	userService := &userServiceStub{}

	responseRecorder := executeReplaceUserRequest(
		t,
		userService,
		"not-a-uuid",
		"application/json",
		replaceUserRequestBody,
	)

	if responseRecorder.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", responseRecorder.Code)
	}
}

func TestReplaceUser_UnsupportedMediaType(t *testing.T) {
	userService := &userServiceStub{}

	responseRecorder := executeReplaceUserRequest(
		t,
		userService,
		testUserID,
		"text/plain",
		replaceUserRequestBody,
	)

	if responseRecorder.Code != http.StatusUnsupportedMediaType {
		t.Errorf("expected status 415, got %d", responseRecorder.Code)
	}
}

func TestReplaceUser_InvalidJSON(t *testing.T) {
	userService := &userServiceStub{}

	responseRecorder := executeReplaceUserRequest(
		t,
		userService,
		testUserID,
		"application/json",
		`{"username":`,
	)

	if responseRecorder.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", responseRecorder.Code)
	}
}

func TestReplaceUser_InvalidInput(t *testing.T) {
	userService := &userServiceStub{
		replace: func(
			ctx context.Context,
			userID string,
			input service.ReplaceUserInput,
		) (domain.User, error) {
			return domain.User{}, service.ErrInvalidInput
		},
	}

	responseRecorder := executeReplaceUserRequest(
		t,
		userService,
		testUserID,
		"application/json",
		replaceUserRequestBody,
	)

	if responseRecorder.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected status 422, got %d", responseRecorder.Code)
	}

	var errorResponse ErrorResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if errorResponse.Code != "VALIDATION_ERROR" {
		t.Errorf("expected error code VALIDATION_ERROR, got %q", errorResponse.Code)
	}
}

func TestReplaceUser_NotFound(t *testing.T) {
	userService := &userServiceStub{
		replace: func(
			ctx context.Context,
			userID string,
			input service.ReplaceUserInput,
		) (domain.User, error) {
			return domain.User{}, service.ErrUserNotFound
		},
	}

	responseRecorder := executeReplaceUserRequest(
		t,
		userService,
		testUserID,
		"application/json",
		replaceUserRequestBody,
	)

	if responseRecorder.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", responseRecorder.Code)
	}

	var errorResponse ErrorResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if errorResponse.Code != "USER_NOT_FOUND" {
		t.Errorf("expected error code USER_NOT_FOUND, got %q", errorResponse.Code)
	}
}

func TestReplaceUser_Conflict(t *testing.T) {
	userService := &userServiceStub{
		replace: func(
			ctx context.Context,
			userID string,
			input service.ReplaceUserInput,
		) (domain.User, error) {
			return domain.User{}, service.ErrUserConflict
		},
	}

	responseRecorder := executeReplaceUserRequest(
		t,
		userService,
		testUserID,
		"application/json",
		replaceUserRequestBody,
	)

	if responseRecorder.Code != http.StatusConflict {
		t.Errorf("expected status 409, got %d", responseRecorder.Code)
	}

	var errorResponse ErrorResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if errorResponse.Code != "USER_CONFLICT" {
		t.Errorf("expected error code USER_CONFLICT, got %q", errorResponse.Code)
	}
}

func TestReplaceUser_ServiceError(t *testing.T) {
	userService := &userServiceStub{
		replace: func(
			ctx context.Context,
			userID string,
			input service.ReplaceUserInput,
		) (domain.User, error) {
			return domain.User{}, errors.New("database connection failed")
		},
	}

	responseRecorder := executeReplaceUserRequest(
		t,
		userService,
		testUserID,
		"application/json",
		replaceUserRequestBody,
	)

	if responseRecorder.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", responseRecorder.Code)
	}

	var errorResponse ErrorResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if errorResponse.Code != "INTERNAL_ERROR" {
		t.Errorf("expected error code INTERNAL_ERROR, got %q", errorResponse.Code)
	}
}

func TestReplaceUser_PersistenceUnavailable(t *testing.T) {
	userService := &userServiceStub{
		replace: func(
			ctx context.Context,
			userID string,
			input service.ReplaceUserInput,
		) (domain.User, error) {
			return domain.User{}, service.ErrServiceUnavailable
		},
	}

	responseRecorder := executeReplaceUserRequest(
		t,
		userService,
		testUserID,
		"application/json",
		replaceUserRequestBody,
	)

	if responseRecorder.Code != http.StatusServiceUnavailable {
		t.Fatalf(
			"expected status 503, got %d: %s",
			responseRecorder.Code,
			responseRecorder.Body.String(),
		)
	}

	var errorResponse ErrorResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if errorResponse.Code != "SERVICE_UNAVAILABLE" {
		t.Errorf(
			"expected error code SERVICE_UNAVAILABLE, got %q",
			errorResponse.Code,
		)
	}
}
