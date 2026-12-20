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

const patchTestUserID = "550e8400-e29b-41d4-a716-446655440000"

func executePatchUserRequest(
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
		http.MethodPatch,
		"/users/"+userID,
		strings.NewReader(body),
	)
	request.Header.Set("Content-Type", contentType)

	responseRecorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(responseRecorder, request)

	return responseRecorder
}

func TestPatchUser_Success(t *testing.T) {
	registeredAt := time.Date(
		2026, time.December, 18, 10, 0, 0, 0, time.UTC,
	)
	updatedAt := registeredAt.Add(time.Hour)

	expectedUser := domain.User{
		ID:           patchTestUserID,
		Username:     "alice-updated",
		Email:        "alice@example.com",
		DisplayName:  "Alice",
		RegisteredAt: registeredAt,
		UpdatedAt:    updatedAt,
	}

	userService := &userServiceStub{
		patch: func(
			ctx context.Context,
			userID string,
			input service.PatchUserInput,
		) (domain.User, error) {
			if userID != patchTestUserID {
				t.Errorf("expected user ID %q, got %q", patchTestUserID, userID)
			}

			if input.Username == nil || *input.Username != "alice-updated" {
				t.Errorf("unexpected username patch: %v", input.Username)
			}

			if input.Email != nil {
				t.Errorf("expected email to be omitted, got %q", *input.Email)
			}

			if input.DisplayName != nil {
				t.Errorf("expected display name to be omitted, got %q", *input.DisplayName)
			}

			return expectedUser, nil
		},
	}

	responseRecorder := executePatchUserRequest(
		t,
		userService,
		patchTestUserID,
		"application/json",
		`{"username":"alice-updated"}`,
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

	if actualUser.Username != expectedUser.Username ||
		actualUser.Email != expectedUser.Email ||
		actualUser.DisplayName != expectedUser.DisplayName ||
		!actualUser.RegisteredAt.Equal(expectedUser.RegisteredAt) ||
		!actualUser.UpdatedAt.Equal(expectedUser.UpdatedAt) {
		t.Errorf("unexpected user response: %+v", actualUser)
	}
}

func TestPatchUser_InvalidUUID(t *testing.T) {
	userService := &userServiceStub{}

	responseRecorder := executePatchUserRequest(
		t,
		userService,
		"invalid-uuid",
		"application/json",
		`{"username":"alice"}`,
	)

	if responseRecorder.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", responseRecorder.Code)
	}
}

func TestPatchUser_UnsupportedMediaType(t *testing.T) {
	userService := &userServiceStub{}

	responseRecorder := executePatchUserRequest(
		t,
		userService,
		patchTestUserID,
		"text/plain",
		`{"username":"alice"}`,
	)

	if responseRecorder.Code != http.StatusUnsupportedMediaType {
		t.Errorf("expected status 415, got %d", responseRecorder.Code)
	}
}

func TestPatchUser_InvalidJSON(t *testing.T) {
	userService := &userServiceStub{}

	responseRecorder := executePatchUserRequest(
		t,
		userService,
		patchTestUserID,
		"application/json",
		`{"username":`,
	)

	if responseRecorder.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", responseRecorder.Code)
	}
}

func TestPatchUser_EmptyObject(t *testing.T) {
	userService := &userServiceStub{}

	responseRecorder := executePatchUserRequest(
		t,
		userService,
		patchTestUserID,
		"application/json",
		`{}`,
	)

	if responseRecorder.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", responseRecorder.Code)
	}
}

func TestPatchUser_NullValue(t *testing.T) {
	userService := &userServiceStub{}

	responseRecorder := executePatchUserRequest(
		t,
		userService,
		patchTestUserID,
		"application/json",
		`{"username":null}`,
	)

	if responseRecorder.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", responseRecorder.Code)
	}
}

func TestPatchUser_UnknownField(t *testing.T) {
	userService := &userServiceStub{}

	responseRecorder := executePatchUserRequest(
		t,
		userService,
		patchTestUserID,
		"application/json",
		`{"unknown":"value"}`,
	)

	if responseRecorder.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", responseRecorder.Code)
	}
}

func TestPatchUser_MergePatchContentType(t *testing.T) {
	userService := &userServiceStub{
		patch: func(
			ctx context.Context,
			userID string,
			input service.PatchUserInput,
		) (domain.User, error) {
			return domain.User{
				ID:          patchTestUserID,
				Username:    "alice-updated",
				Email:       "alice@example.com",
				DisplayName: "Alice",
			}, nil
		},
	}

	responseRecorder := executePatchUserRequest(
		t,
		userService,
		patchTestUserID,
		"application/merge-patch+json",
		`{"username":"alice-updated"}`,
	)

	if responseRecorder.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", responseRecorder.Code)
	}
}
func TestPatchUser_ServiceErrors(t *testing.T) {
	testCases := []struct {
		name           string
		serviceError   error
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "invalid input",
			serviceError:   service.ErrInvalidInput,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCode:   "VALIDATION_ERROR",
		},
		{
			name:           "user not found",
			serviceError:   service.ErrUserNotFound,
			expectedStatus: http.StatusNotFound,
			expectedCode:   "USER_NOT_FOUND",
		},
		{
			name:           "user conflict",
			serviceError:   service.ErrUserConflict,
			expectedStatus: http.StatusConflict,
			expectedCode:   "USER_CONFLICT",
		},
		{
			name:           "internal error",
			serviceError:   errors.New("database connection failed"),
			expectedStatus: http.StatusInternalServerError,
			expectedCode:   "INTERNAL_ERROR",
		},
		{
			name:           "persistence unavailable",
			serviceError:   service.ErrServiceUnavailable,
			expectedStatus: http.StatusServiceUnavailable,
			expectedCode:   "SERVICE_UNAVAILABLE",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			userService := &userServiceStub{
				patch: func(
					ctx context.Context,
					userID string,
					input service.PatchUserInput,
				) (domain.User, error) {
					return domain.User{}, testCase.serviceError
				},
			}

			responseRecorder := executePatchUserRequest(
				t,
				userService,
				patchTestUserID,
				"application/json",
				`{"username":"alice-updated"}`,
			)

			if responseRecorder.Code != testCase.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d",
					testCase.expectedStatus,
					responseRecorder.Code,
				)
			}

			var errorResponse ErrorResponse
			if err := json.NewDecoder(responseRecorder.Body).Decode(&errorResponse); err != nil {
				t.Fatalf("failed to decode error response: %v", err)
			}

			if errorResponse.Code != testCase.expectedCode {
				t.Errorf(
					"expected error code %q, got %q",
					testCase.expectedCode,
					errorResponse.Code,
				)
			}
		})
	}
}
