package httpserver

import (
	"errors"
	"net/http"
	"strings"

	"github.com/aurelienog/office-presence/internal/service"
	"github.com/google/uuid"
)

// replaceUser handles requests to replace a user's editable information.
func (server *Server) replaceUser(
	writer http.ResponseWriter,
	request *http.Request,
) {
	userID := request.PathValue("userId")

	if _, err := uuid.Parse(userID); err != nil {
		writeAPIError(
			writer,
			request,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"User ID must be a valid UUID",
		)
		return
	}

	var replaceRequest UserReplaceRequest

	if !decodeReplaceRequest(writer, request, &replaceRequest) {
		return
	}

	user, err := server.userService.Replace(
		request.Context(),
		userID,
		service.ReplaceUserInput{
			Username:    replaceRequest.Username,
			Email:       replaceRequest.Email,
			DisplayName: replaceRequest.DisplayName,
		},
	)
	if err != nil {
		server.handleReplaceUserError(writer, request, err)
		return
	}

	writeJSON(
		writer,
		http.StatusOK,
		toUserResponse(user),
	)
}

// decodeReplaceRequest validates the Content-Type and decodes the JSON body.
func decodeReplaceRequest(
	writer http.ResponseWriter,
	request *http.Request,
	destination *UserReplaceRequest,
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

// handleReplaceUserError maps service errors to HTTP responses.
func (server *Server) handleReplaceUserError(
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
			"User data is invalid",
		)

	case errors.Is(err, service.ErrUserNotFound):
		writeAPIError(
			writer,
			request,
			http.StatusNotFound,
			"USER_NOT_FOUND",
			"User not found",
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
			"Failed to replace user",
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
