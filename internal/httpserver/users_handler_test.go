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

func TestListUsers_DefaultPagination(t *testing.T) {
	userService := &userServiceStub{
		list: func(
			ctx context.Context,
			input service.ListUsersInput,
		) ([]domain.User, int, error) {
			if input.Limit != 20 {
				t.Errorf("expected limit 20, got %d", input.Limit)
			}
			if input.Offset != 0 {
				t.Errorf("expected offset 0, got %d", input.Offset)
			}

			return []domain.User{}, 0, nil
		},
	}

	logger := slog.New(slog.NewTextHandler(
		&strings.Builder{},
		nil,
	))

	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodGet,
		"/users",
		nil,
	)

	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusOK,
			responseRecorder.Code,
			responseRecorder.Body.String(),
		)
	}

	var actualResponse UserListResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&actualResponse); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if actualResponse.Limit != 20 {
		t.Errorf("expected response limit 20, got %d", actualResponse.Limit)
	}
	if actualResponse.Offset != 0 {
		t.Errorf("expected response offset 0, got %d", actualResponse.Offset)
	}
	if actualResponse.Total != 0 {
		t.Errorf("expected total 0, got %d", actualResponse.Total)
	}
	if actualResponse.Items == nil {
		t.Error("expected items to be an empty array, got nil")
	}
}

func TestListUsers_CustomPagination(t *testing.T) {
	userService := &userServiceStub{
		list: func(
			ctx context.Context,
			input service.ListUsersInput,
		) ([]domain.User, int, error) {
			if input.Limit != 10 {
				t.Errorf("expected limit 10, got %d", input.Limit)
			}
			if input.Offset != 5 {
				t.Errorf("expected offset 5, got %d", input.Offset)
			}

			return []domain.User{}, 0, nil
		},
	}

	logger := slog.New(slog.NewTextHandler(
		&strings.Builder{},
		nil,
	))

	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodGet,
		"/users?limit=10&offset=5",
		nil,
	)

	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusOK,
			responseRecorder.Code,
			responseRecorder.Body.String(),
		)
	}

	var actualResponse UserListResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&actualResponse); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if actualResponse.Limit != 10 {
		t.Errorf("expected response limit 10, got %d", actualResponse.Limit)
	}
	if actualResponse.Offset != 5 {
		t.Errorf("expected response offset 5, got %d", actualResponse.Offset)
	}
}

func TestListUsers_InvalidPagination(t *testing.T) {
	testCases := []struct {
		name string
		path string
	}{
		{
			name: "zero limit",
			path: "/users?limit=0",
		},
		{
			name: "limit above maximum",
			path: "/users?limit=101",
		},
		{
			name: "non-numeric limit",
			path: "/users?limit=abc",
		},
		{
			name: "negative offset",
			path: "/users?offset=-1",
		},
		{
			name: "repeated limit",
			path: "/users?limit=10&limit=20",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			userService := &userServiceStub{
				list: func(
					ctx context.Context,
					input service.ListUsersInput,
				) ([]domain.User, int, error) {
					t.Error("List should not be called for invalid pagination")
					return nil, 0, nil
				},
			}

			logger := slog.New(slog.NewTextHandler(
				&strings.Builder{},
				nil,
			))

			server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

			request := httptest.NewRequest(
				http.MethodGet,
				testCase.path,
				nil,
			)

			responseRecorder := httptest.NewRecorder()

			server.Handler().ServeHTTP(responseRecorder, request)

			if responseRecorder.Code != http.StatusBadRequest {
				t.Errorf(
					"expected status %d, got %d",
					http.StatusBadRequest,
					responseRecorder.Code,
				)
			}
		})
	}
}

func TestListUsers_Success(t *testing.T) {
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
		list: func(
			ctx context.Context,
			input service.ListUsersInput,
		) ([]domain.User, int, error) {
			return []domain.User{expectedUser}, 1, nil
		},
	}

	logger := slog.New(slog.NewTextHandler(
		&strings.Builder{},
		nil,
	))

	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(http.MethodGet, "/users", nil)
	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", responseRecorder.Code)
	}

	var actualResponse UserListResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&actualResponse); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if actualResponse.Total != 1 {
		t.Errorf("expected total 1, got %d", actualResponse.Total)
	}

	if len(actualResponse.Items) != 1 {
		t.Fatalf("expected 1 user, got %d", len(actualResponse.Items))
	}

	actualUser := actualResponse.Items[0]

	if actualUser.ID != expectedUser.ID ||
		actualUser.Username != expectedUser.Username ||
		actualUser.Email != expectedUser.Email ||
		actualUser.DisplayName != expectedUser.DisplayName ||
		!actualUser.RegisteredAt.Equal(expectedUser.RegisteredAt) ||
		!actualUser.UpdatedAt.Equal(expectedUser.UpdatedAt) {
		t.Errorf("unexpected user response: %+v", actualUser)
	}
}

func TestListUsers_ServiceError(t *testing.T) {
	userService := &userServiceStub{
		list: func(
			ctx context.Context,
			input service.ListUsersInput,
		) ([]domain.User, int, error) {
			return nil, 0, errors.New("database connection failed")
		},
	}

	logger := slog.New(slog.NewTextHandler(
		&strings.Builder{},
		nil,
	))

	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodGet,
		"/users",
		nil,
	)

	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			responseRecorder.Code,
		)
	}

	var actualResponse ErrorResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&actualResponse); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if actualResponse.Code != "INTERNAL_ERROR" {
		t.Errorf("expected error code INTERNAL_ERROR, got %q", actualResponse.Code)
	}

	if actualResponse.RequestID == "" {
		t.Error("expected requestId to be present")
	}
}

func TestListUsers_PersistenceUnavailable(t *testing.T) {
	userService := &userServiceStub{
		list: func(
			ctx context.Context,
			input service.ListUsersInput,
		) ([]domain.User, int, error) {
			return nil, 0, service.ErrServiceUnavailable
		},
	}

	logger := slog.New(slog.NewTextHandler(
		&strings.Builder{},
		nil,
	))

	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(http.MethodGet, "/users", nil)
	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusServiceUnavailable {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusServiceUnavailable,
			responseRecorder.Code,
			responseRecorder.Body.String(),
		)
	}

	var actualResponse ErrorResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&actualResponse); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if actualResponse.Code != "SERVICE_UNAVAILABLE" {
		t.Errorf(
			"expected error code SERVICE_UNAVAILABLE, got %q",
			actualResponse.Code,
		)
	}

	if actualResponse.RequestID == "" {
		t.Error("expected requestId to be present")
	}
}

func TestCountUsers_PersistenceUnavailable(t *testing.T) {
	userService := &userServiceStub{
		list: func(
			ctx context.Context,
			input service.ListUsersInput,
		) ([]domain.User, int, error) {
			return nil, 0, service.ErrServiceUnavailable
		},
	}

	logger := slog.New(slog.NewTextHandler(
		&strings.Builder{},
		nil,
	))

	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(http.MethodHead, "/users", nil)
	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusServiceUnavailable {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusServiceUnavailable,
			responseRecorder.Code,
		)
	}

	if responseRecorder.Body.Len() != 0 {
		t.Errorf(
			"expected empty response body, got %q",
			responseRecorder.Body.String(),
		)
	}

	if responseRecorder.Header().Get("X-Total-Count") != "" {
		t.Error("expected X-Total-Count header to be absent")
	}
}
func TestCountUsers_ResponseCases(t *testing.T) {
	tests := []struct {
		name           string
		query          string
		listError      error
		total          int
		expectedStatus int
		expectedCount  string
	}{
		{
			name:           "success",
			total:          7,
			expectedStatus: http.StatusOK,
			expectedCount:  "7",
		},
		{
			name:           "invalid pagination",
			query:          "?limit=0",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unexpected service error",
			listError:      errors.New("unexpected database error"),
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "request timeout",
			listError:      context.DeadlineExceeded,
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userService := &userServiceStub{
				list: func(
					ctx context.Context,
					input service.ListUsersInput,
				) ([]domain.User, int, error) {
					return nil, tt.total, tt.listError
				},
			}

			logger := slog.New(slog.NewTextHandler(
				&strings.Builder{},
				nil,
			))

			server := NewServer(
				userService,
				&healthCheckerStub{},
				logger,
				5*time.Second,
			)

			request := httptest.NewRequest(
				http.MethodHead,
				"/users"+tt.query,
				nil,
			)
			responseRecorder := httptest.NewRecorder()

			server.Handler().ServeHTTP(responseRecorder, request)

			if responseRecorder.Code != tt.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d",
					tt.expectedStatus,
					responseRecorder.Code,
				)
			}

			if responseRecorder.Body.Len() != 0 {
				t.Errorf(
					"expected empty response body, got %q",
					responseRecorder.Body.String(),
				)
			}

			if got := responseRecorder.Header().Get("X-Total-Count"); got != tt.expectedCount {
				t.Errorf(
					"expected X-Total-Count %q, got %q",
					tt.expectedCount,
					got,
				)
			}
		})
	}
}
