package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/service"
)

func TestRequestTimeoutReturnsAPIError(t *testing.T) {
	timeout := 50 * time.Millisecond

	userID := "550e8400-e29b-41d4-a716-446655440000"

	testCases := []struct {
		name           string
		method         string
		path           string
		body           string
		contentType    string
		expectedStatus int
		configureStub  func(*userServiceStub)
	}{
		{
			name:           "register user",
			method:         http.MethodPost,
			path:           "/registrations",
			body:           `{"username":"john.doe","email":"john@example.com","displayName":"John Doe"}`,
			contentType:    "application/json",
			expectedStatus: http.StatusInternalServerError,
			configureStub: func(stub *userServiceStub) {
				stub.register = func(ctx context.Context, input service.RegisterUserInput) (domain.User, error) {
					<-ctx.Done()
					return domain.User{}, ctx.Err()
				}
			},
		},
		{
			name:           "list users",
			method:         http.MethodGet,
			path:           "/users",
			expectedStatus: http.StatusServiceUnavailable,
			configureStub: func(stub *userServiceStub) {
				stub.list = func(ctx context.Context, input service.ListUsersInput) ([]domain.User, int, error) {
					<-ctx.Done()
					return nil, 0, ctx.Err()
				}
			},
		},
		{
			name:           "count users",
			method:         http.MethodHead,
			path:           "/users",
			expectedStatus: http.StatusServiceUnavailable,
			configureStub: func(stub *userServiceStub) {
				stub.list = func(ctx context.Context, input service.ListUsersInput) ([]domain.User, int, error) {
					<-ctx.Done()
					return nil, 0, ctx.Err()
				}
			},
		},
		{
			name:           "get user",
			method:         http.MethodGet,
			path:           "/users/" + userID,
			expectedStatus: http.StatusInternalServerError,
			configureStub: func(stub *userServiceStub) {
				stub.getByID = func(ctx context.Context, id string) (domain.User, error) {
					<-ctx.Done()
					return domain.User{}, ctx.Err()
				}
			},
		},
		{
			name:           "replace user",
			method:         http.MethodPut,
			path:           "/users/" + userID,
			body:           `{"username":"john.doe","email":"john@example.com","displayName":"John Doe"}`,
			contentType:    "application/json",
			expectedStatus: http.StatusInternalServerError,
			configureStub: func(stub *userServiceStub) {
				stub.replace = func(ctx context.Context, id string, input service.ReplaceUserInput) (domain.User, error) {
					<-ctx.Done()
					return domain.User{}, ctx.Err()
				}
			},
		},
		{
			name:           "patch user",
			method:         http.MethodPatch,
			path:           "/users/" + userID,
			body:           `{"displayName":"Updated Name"}`,
			contentType:    "application/merge-patch+json",
			expectedStatus: http.StatusInternalServerError,
			configureStub: func(stub *userServiceStub) {
				stub.patch = func(ctx context.Context, id string, input service.PatchUserInput) (domain.User, error) {
					<-ctx.Done()
					return domain.User{}, ctx.Err()
				}
			},
		},
		{
			name:           "delete user",
			method:         http.MethodDelete,
			path:           "/users/" + userID,
			expectedStatus: http.StatusInternalServerError,
			configureStub: func(stub *userServiceStub) {
				stub.delete = func(ctx context.Context, id string) error {
					<-ctx.Done()
					return ctx.Err()
				}
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			userService := &userServiceStub{}
			testCase.configureStub(userService)

			logger := slog.New(slog.NewTextHandler(io.Discard, nil))

			server := NewServer(
				userService,
				nil,
				logger,
				timeout,
			)

			request := httptest.NewRequest(
				testCase.method,
				testCase.path,
				strings.NewReader(testCase.body),
			)

			if testCase.contentType != "" {
				request.Header.Set("Content-Type", testCase.contentType)
			}

			responseRecorder := httptest.NewRecorder()

			server.Handler().ServeHTTP(responseRecorder, request)

			if responseRecorder.Code != testCase.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d",
					testCase.expectedStatus,
					responseRecorder.Code,
				)
			}

			if responseRecorder.Header().Get("X-Request-ID") == "" {
				t.Error("expected X-Request-ID response header")
			}

			// HEAD responses must not contain a response body.
			if testCase.method == http.MethodHead {
				return
			}

			var response struct {
				Code      string          `json:"code"`
				Message   string          `json:"message"`
				RequestID string          `json:"requestId"`
				Details   json.RawMessage `json:"details"`
			}

			if err := json.Unmarshal(responseRecorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("failed to decode API error response: %v", err)
			}

			if response.Code != "REQUEST_TIMEOUT" {
				t.Errorf("expected error code REQUEST_TIMEOUT, got %q", response.Code)
			}

			if response.Message == "" {
				t.Error("expected a non-empty error message")
			}

			if response.RequestID != responseRecorder.Header().Get("X-Request-ID") {
				t.Errorf(
					"expected response requestId %q, got %q",
					responseRecorder.Header().Get("X-Request-ID"),
					response.RequestID,
				)
			}

			if response.Details == nil {
				t.Error("expected details field in API error response")
			}
		})
	}
}

func TestClientCancellationPropagatesToService(t *testing.T) {
	serviceStarted := make(chan struct{})
	serviceCanceled := make(chan error, 1)

	userService := &userServiceStub{
		list: func(
			ctx context.Context,
			input service.ListUsersInput,
		) ([]domain.User, int, error) {
			close(serviceStarted)
			<-ctx.Done()

			serviceCanceled <- ctx.Err()

			return nil, 0, ctx.Err()
		},
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	server := NewServer(
		userService,
		nil,
		logger,
		time.Second,
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	request := httptest.NewRequest(http.MethodGet, "/users", nil)
	request = request.WithContext(ctx)

	responseRecorder := httptest.NewRecorder()
	handlerDone := make(chan struct{})

	go func() {
		server.Handler().ServeHTTP(responseRecorder, request)
		close(handlerDone)
	}()

	select {
	case <-serviceStarted:
	case <-time.After(time.Second):
		t.Fatal("service was not called")
	}

	cancel()

	select {
	case err := <-serviceCanceled:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("service did not receive request cancellation")
	}

	select {
	case <-handlerDone:
	case <-time.After(time.Second):
		t.Fatal("HTTP handler did not finish after cancellation")
	}
}
