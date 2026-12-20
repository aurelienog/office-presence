package httpserver

import (
	"errors"
	"net/http"
	"strings"

	"github.com/aurelienog/office-presence/internal/service"
	"github.com/google/uuid"
)

// patchUser handles requests to partially update a user's information.
func (server *Server) patchUser(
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

	var patchRequest UserPatchRequest

	if !decodePatchRequest(writer, request, &patchRequest) {
		return
	}

	if patchRequest.Username == nil &&
		patchRequest.Email == nil &&
		patchRequest.DisplayName == nil {
		writeAPIError(
			writer,
			request,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"At least one field must be provided",
		)
		return
	}

	user, err := server.userService.Patch(
		request.Context(),
		userID,
		service.PatchUserInput{
			Username:    patchRequest.Username,
			Email:       patchRequest.Email,
			DisplayName: patchRequest.DisplayName,
		},
	)
	if err != nil {
		server.handlePatchUserError(writer, request, err)
		return
	}

	writeJSON(
		writer,
		http.StatusOK,
		toUserResponse(user),
	)
}

// decodePatchRequest validates the Content-Type and decodes the JSON body.
func decodePatchRequest(
	writer http.ResponseWriter,
	request *http.Request,
	destination *UserPatchRequest,
) bool {
	contentType := request.Header.Get("Content-Type")
	mediaType, _, _ := strings.Cut(contentType, ";")
	mediaType = strings.TrimSpace(mediaType)

	if !strings.EqualFold(mediaType, "application/json") &&
		!strings.EqualFold(mediaType, "application/merge-patch+json") {
		writeAPIError(
			writer,
			request,
			http.StatusUnsupportedMediaType,
			"UNSUPPORTED_MEDIA_TYPE",
			"Content-Type must be application/json or application/merge-patch+json",
		)
		return false
	}

	if err := decodePatchJSON(request, destination); err != nil {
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

// handlePatchUserError maps service errors to HTTP responses.
func (server *Server) handlePatchUserError(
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
			"Failed to patch user",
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
