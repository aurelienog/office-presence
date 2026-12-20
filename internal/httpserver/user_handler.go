package httpserver

import (
	"errors"
	"net/http"

	"github.com/aurelienog/office-presence/internal/service"
	"github.com/google/uuid"
)

// getUserByID handles requests to retrieve a user by their ID.
func (server *Server) getUserByID(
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

	user, err := server.userService.GetByID(
		request.Context(),
		userID,
	)
	if err != nil {
		server.handleGetUserError(writer, request, err)
		return
	}

	writeJSON(
		writer,
		http.StatusOK,
		toUserResponse(user),
	)
}

// handleGetUserError maps service errors to HTTP responses.
func (server *Server) handleGetUserError(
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

	case errors.Is(err, service.ErrUserNotFound):
		writeAPIError(
			writer,
			request,
			http.StatusNotFound,
			"USER_NOT_FOUND",
			"User not found",
		)

	default:
		server.logger.ErrorContext(
			request.Context(),
			"Failed to get user",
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
