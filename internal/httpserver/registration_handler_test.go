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

	"github.com/google/uuid"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/service"
)

func TestRegisterUser_Success(t *testing.T) {
	registeredAt := time.Date(
		2026, time.December, 18, 10, 0, 0, 0, time.UTC,
	)
	updatedAt := registeredAt

	expectedUser := domain.User{
		ID:           "550e8400-e29b-41d4-a716-446655440000",
		Username:     "alice",
		Email:        "alice@example.com",
		DisplayName:  "Alice Smith",
		RegisteredAt: registeredAt,
		UpdatedAt:    updatedAt,
	}

	userService := &userServiceStub{
		register: func(
			ctx context.Context,
			input service.RegisterUserInput,
		) (domain.User, error) {
			if input.Username != "alice" {
				t.Errorf("expected username alice, got %q", input.Username)
			}
			if input.Email != "alice@example.com" {
				t.Errorf("expected email alice@example.com, got %q", input.Email)
			}
			if input.DisplayName != "Alice Smith" {
				t.Errorf("expected display name Alice Smith, got %q", input.DisplayName)
			}

			return expectedUser, nil
		},
	}

	logger := slog.New(slog.NewTextHandler(
		&strings.Builder{},
		nil,
	))

	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	requestBody := `{
		"username": "alice",
		"email": "alice@example.com",
		"displayName": "Alice Smith"
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/registrations",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusCreated,
			responseRecorder.Code,
			responseRecorder.Body.String(),
		)
	}

	if responseRecorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected Content-Type application/json")
	}

	expectedLocation := "/users/" + expectedUser.ID
	if responseRecorder.Header().Get("Location") != expectedLocation {
		t.Errorf(
			"expected Location %q, got %q",
			expectedLocation,
			responseRecorder.Header().Get("Location"),
		)
	}

	requestID := responseRecorder.Header().Get("X-Request-ID")
	if _, err := uuid.Parse(requestID); err != nil {
		t.Errorf("expected a valid X-Request-ID UUID, got %q", requestID)
	}

	var actualUser UserResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&actualUser); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if actualUser != (UserResponse{
		ID:           expectedUser.ID,
		Username:     expectedUser.Username,
		Email:        expectedUser.Email,
		DisplayName:  expectedUser.DisplayName,
		RegisteredAt: expectedUser.RegisteredAt,
		UpdatedAt:    expectedUser.UpdatedAt,
	}) {
		t.Errorf("unexpected response user: %+v", actualUser)
	}
}

func TestRegisterUser_ErrorResponses(t *testing.T) {
	tests := []struct {
		name           string
		contentType    string
		body           string
		serviceError   error
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "invalid JSON",
			contentType:    "application/json",
			body:           `{"username":`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "INVALID_REQUEST",
		},
		{
			name:           "unsupported content type",
			contentType:    "text/plain",
			body:           `{"username":"alice"}`,
			expectedStatus: http.StatusUnsupportedMediaType,
			expectedCode:   "UNSUPPORTED_MEDIA_TYPE",
		},
		{
			name:           "invalid registration data",
			contentType:    "application/json",
			body:           `{"username":"alice","email":"alice@example.com","displayName":"Alice"}`,
			serviceError:   service.ErrInvalidInput,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCode:   "VALIDATION_ERROR",
		},
		{
			name:           "user conflict",
			contentType:    "application/json",
			body:           `{"username":"alice","email":"alice@example.com","displayName":"Alice"}`,
			serviceError:   service.ErrUserConflict,
			expectedStatus: http.StatusConflict,
			expectedCode:   "USER_CONFLICT",
		},
		{
			name:           "unexpected service error",
			contentType:    "application/json",
			body:           `{"username":"alice","email":"alice@example.com","displayName":"Alice"}`,
			serviceError:   errors.New("database failure"),
			expectedStatus: http.StatusInternalServerError,
			expectedCode:   "INTERNAL_ERROR",
		},
		{
			name:           "persistence unavailable",
			contentType:    "application/json",
			body:           `{"username":"alice","email":"alice@example.com","displayName":"Alice"}`,
			serviceError:   service.ErrServiceUnavailable,
			expectedStatus: http.StatusServiceUnavailable,
			expectedCode:   "SERVICE_UNAVAILABLE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userService := &userServiceStub{
				register: func(
					context.Context,
					service.RegisterUserInput,
				) (domain.User, error) {
					if tt.serviceError == nil {
						t.Fatal("Register should not be called")
					}
					return domain.User{}, tt.serviceError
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
				http.MethodPost,
				"/registrations",
				strings.NewReader(tt.body),
			)
			request.Header.Set("Content-Type", tt.contentType)

			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, request)

			if response.Code != tt.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d: %s",
					tt.expectedStatus,
					response.Code,
					response.Body.String(),
				)
			}

			var apiError ErrorResponse
			if err := json.NewDecoder(response.Body).Decode(&apiError); err != nil {
				t.Fatalf("failed to decode error response: %v", err)
			}

			if apiError.Code != tt.expectedCode {
				t.Errorf(
					"expected error code %q, got %q",
					tt.expectedCode,
					apiError.Code,
				)
			}

			if apiError.RequestID == "" {
				t.Error("expected a non-empty request ID")
			}
		})
	}
}
