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

	"github.com/aurelienog/office-presence/internal/service"
)

const deleteTestUserID = "550e8400-e29b-41d4-a716-446655440000"

func executeDeleteUserRequest(
	t *testing.T,
	userService *userServiceStub,
	userID string,
) *httptest.ResponseRecorder {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(&strings.Builder{}, nil))
	server := NewServer(userService, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodDelete,
		"/users/"+userID,
		nil,
	)

	responseRecorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(responseRecorder, request)

	return responseRecorder
}

func TestDeleteUser_Success(t *testing.T) {
	userService := &userServiceStub{
		delete: func(
			ctx context.Context,
			userID string,
		) error {
			if userID != deleteTestUserID {
				t.Errorf(
					"expected user ID %q, got %q",
					deleteTestUserID,
					userID,
				)
			}

			return nil
		},
	}

	responseRecorder := executeDeleteUserRequest(
		t,
		userService,
		deleteTestUserID,
	)

	if responseRecorder.Code != http.StatusNoContent {
		t.Fatalf(
			"expected status 204, got %d: %s",
			responseRecorder.Code,
			responseRecorder.Body.String(),
		)
	}

	if responseRecorder.Body.Len() != 0 {
		t.Errorf(
			"expected empty response body, got %q",
			responseRecorder.Body.String(),
		)
	}
}

func TestDeleteUser_InvalidUUID(t *testing.T) {
	userService := &userServiceStub{}

	responseRecorder := executeDeleteUserRequest(
		t,
		userService,
		"invalid-uuid",
	)

	if responseRecorder.Code != http.StatusBadRequest {
		t.Errorf(
			"expected status 400, got %d",
			responseRecorder.Code,
		)
	}
}

func TestDeleteUser_ServiceErrors(t *testing.T) {
	testCases := []struct {
		name           string
		serviceError   error
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "user not found",
			serviceError:   service.ErrUserNotFound,
			expectedStatus: http.StatusNotFound,
			expectedCode:   "USER_NOT_FOUND",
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
				delete: func(
					ctx context.Context,
					userID string,
				) error {
					return testCase.serviceError
				},
			}

			responseRecorder := executeDeleteUserRequest(
				t,
				userService,
				deleteTestUserID,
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
				t.Fatalf(
					"failed to decode error response: %v",
					err,
				)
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
