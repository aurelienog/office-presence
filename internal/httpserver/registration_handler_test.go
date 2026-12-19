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

type userServiceStub struct {
	register func(
		ctx context.Context,
		input service.RegisterUserInput,
	) (domain.User, error)

	list func(
		ctx context.Context,
		input service.ListUsersInput,
	) ([]domain.User, int, error)
}

func (stub *userServiceStub) Register(
	ctx context.Context,
	input service.RegisterUserInput,
) (domain.User, error) {
	return stub.register(ctx, input)
}

func (stub *userServiceStub) List(
	ctx context.Context,
	input service.ListUsersInput,
) ([]domain.User, int, error) {
	return stub.list(ctx, input)
}

func (stub *userServiceStub) GetByID(
	ctx context.Context,
	userID string,
) (domain.User, error) {
	return domain.User{}, errors.New("not implemented")
}

func (stub *userServiceStub) Replace(
	ctx context.Context,
	userID string,
	input service.ReplaceUserInput,
) (domain.User, error) {
	return domain.User{}, errors.New("not implemented")
}

func (stub *userServiceStub) Patch(
	ctx context.Context,
	userID string,
	input service.PatchUserInput,
) (domain.User, error) {
	return domain.User{}, errors.New("not implemented")
}

func (stub *userServiceStub) Delete(
	ctx context.Context,
	userID string,
) error {
	return errors.New("not implemented")
}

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

	server := NewServer(userService, logger)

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
