package httpserver

import (
	"errors"
	"net/http"
	"strings"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/service"
)

// registerUser handles user registration requests.
func (server *Server) registerUser(
	writer http.ResponseWriter,
	request *http.Request,
) {
	var registrationRequest UserRegistrationRequest

	if !decodeRegistrationRequest(writer, request, &registrationRequest) {
		return
	}

	user, err := server.userService.Register(
		request.Context(),
		service.RegisterUserInput{
			Username:    registrationRequest.Username,
			Email:       registrationRequest.Email,
			DisplayName: registrationRequest.DisplayName,
		},
	)

	if err != nil {
		server.handleRegistrationError(writer, request, err)
		return
	}

	writeRegistrationResponse(writer, user)
}

// decodeRegistrationRequest validates the Content-Type and decodes the JSON body.
func decodeRegistrationRequest(
	writer http.ResponseWriter,
	request *http.Request,
	destination *UserRegistrationRequest,
) bool {
	contentType := request.Header.Get("Content-Type")
	mediaType, _, _ := strings.Cut(contentType, ";")

	if !strings.EqualFold(strings.TrimSpace(mediaType), "application/json") {
		writeAPIError(
			writer,
			request,
			http.StatusUnsupportedMediaType,
			"UNSUPPORTED_MEDIA_TYPE",
			"Content-Type must be application/json",
		)
		return false
	}

	if err := decodeJSON(request, destination); err != nil {
		if handleContextError(
			writer,
			request,
			request.Context().Err(),
			http.StatusInternalServerError,
		) {
			return false
		}

		writeAPIError(
			writer,
			request,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"Request body must contain a valid JSON object",
		)
		return false
	}

	return true
}

// handleRegistrationError maps service errors to HTTP responses.
func (server *Server) handleRegistrationError(
	writer http.ResponseWriter,
	request *http.Request,
	err error,
) {
	if handleContextError(
		writer,
		request,
		err,
		http.StatusInternalServerError,
	) {
		return
	}

	switch {
	case errors.Is(err, service.ErrServiceUnavailable):
		writeAPIError(
			writer,
			request,
			http.StatusServiceUnavailable,
			"SERVICE_UNAVAILABLE",
			"Persistence is unavailable",
		)
	case errors.Is(err, service.ErrInvalidInput):
		writeAPIError(
			writer,
			request,
			http.StatusUnprocessableEntity,
			"VALIDATION_ERROR",
			"Registration data is invalid",
		)

	case errors.Is(err, service.ErrUserConflict):
		writeAPIError(
			writer,
			request,
			http.StatusConflict,
			"USER_CONFLICT",
			"Username or email is already registered",
		)

	default:
		server.logger.ErrorContext(
			request.Context(),
			"Failed to register user",
			"error", err,
		)

		writeAPIError(
			writer,
			request,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"An internal error occurred",
		)
	}
}

// writeRegistrationResponse writes the successful registration response.
func writeRegistrationResponse(
	writer http.ResponseWriter,
	user domain.User,
) {
	userResponse := toUserResponse(user)

	writer.Header().Set("Location", "/users/"+user.ID)
	writeJSON(writer, http.StatusCreated, userResponse)
}
