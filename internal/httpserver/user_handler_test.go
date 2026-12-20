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

func TestGetUserByID_Success(t *testing.T) {
	registeredAt := time.Date(
		2026, time.December, 18, 10, 0, 0, 0, time.UTC,
	)

	expectedUser := domain.User{
		ID:           "550e8400-e29b-41d4-a716-446655440000",
		Username:     "alice",
		Email:        "alice@example.com",
		DisplayName:  "Alice Smith",
		RegisteredAt: registeredAt,
		UpdatedAt:    registeredAt,
	}

	userService := &userServiceStub{
		getByID: func(
			ctx context.Context,
			userID string,
		) (domain.User, error) {
			if userID != expectedUser.ID {
				t.Errorf("expected user ID %q, got %q", expectedUser.ID, userID)
			}

			return expectedUser, nil
		},
	}

	logger := slog.New(slog.NewTextHandler(&strings.Builder{}, nil))
	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodGet,
		"/users/"+expectedUser.ID,
		nil,
	)
	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", responseRecorder.Code)
	}

	var actualResponse UserResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&actualResponse); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if actualResponse.ID != expectedUser.ID ||
		actualResponse.Username != expectedUser.Username ||
		actualResponse.Email != expectedUser.Email ||
		actualResponse.DisplayName != expectedUser.DisplayName ||
		!actualResponse.RegisteredAt.Equal(expectedUser.RegisteredAt) ||
		!actualResponse.UpdatedAt.Equal(expectedUser.UpdatedAt) {
		t.Errorf("unexpected user response: %+v", actualResponse)
	}
}

func TestGetUserByID_InvalidUUID(t *testing.T) {
	userService := &userServiceStub{
		getByID: func(
			ctx context.Context,
			userID string,
		) (domain.User, error) {
			t.Error("GetByID should not be called for an invalid UUID")
			return domain.User{}, nil
		},
	}

	logger := slog.New(slog.NewTextHandler(&strings.Builder{}, nil))
	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodGet,
		"/users/not-a-uuid",
		nil,
	)
	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", responseRecorder.Code)
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	userService := &userServiceStub{
		getByID: func(
			ctx context.Context,
			userID string,
		) (domain.User, error) {
			return domain.User{}, service.ErrUserNotFound
		},
	}

	logger := slog.New(slog.NewTextHandler(&strings.Builder{}, nil))
	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodGet,
		"/users/550e8400-e29b-41d4-a716-446655440000",
		nil,
	)
	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", responseRecorder.Code)
	}

	var errorResponse ErrorResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if errorResponse.Code != "USER_NOT_FOUND" {
		t.Errorf(
			"expected error code USER_NOT_FOUND, got %q",
			errorResponse.Code,
		)
	}
}

func TestGetUserByID_ServiceError(t *testing.T) {
	userService := &userServiceStub{
		getByID: func(
			ctx context.Context,
			userID string,
		) (domain.User, error) {
			return domain.User{}, errors.New("database connection failed")
		},
	}

	logger := slog.New(slog.NewTextHandler(&strings.Builder{}, nil))
	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodGet,
		"/users/550e8400-e29b-41d4-a716-446655440000",
		nil,
	)
	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", responseRecorder.Code)
	}

	var errorResponse ErrorResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if errorResponse.Code != "INTERNAL_ERROR" {
		t.Errorf(
			"expected error code INTERNAL_ERROR, got %q",
			errorResponse.Code,
		)
	}
}
func TestGetUserByID_PersistenceUnavailable(t *testing.T) {
	userService := &userServiceStub{
		getByID: func(
			ctx context.Context,
			userID string,
		) (domain.User, error) {
			return domain.User{}, service.ErrServiceUnavailable
		},
	}

	logger := slog.New(slog.NewTextHandler(&strings.Builder{}, nil))
	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodGet,
		"/users/550e8400-e29b-41d4-a716-446655440000",
		nil,
	)
	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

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
