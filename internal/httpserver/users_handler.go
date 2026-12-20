package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/aurelienog/office-presence/internal/service"
)

// listUsers handles requests to retrieve the registered users.
func (server *Server) listUsers(
	writer http.ResponseWriter,
	request *http.Request,
) {
	limit, offset, err := parseUserListParameters(request)
	if err != nil {
		writeAPIError(
			writer,
			request,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			err.Error(),
		)
		return
	}

	users, total, err := server.userService.List(
		request.Context(),
		service.ListUsersInput{
			Limit:  limit,
			Offset: offset,
		},
	)

	if err != nil {
		if handleContextError(
			writer,
			request,
			err,
			http.StatusServiceUnavailable,
		) {
			return
		}
		if errors.Is(err, service.ErrServiceUnavailable) {
			writeAPIError(
				writer,
				request,
				http.StatusServiceUnavailable,
				"SERVICE_UNAVAILABLE",
				"Persistence is unavailable",
			)
			return
		}

		server.logger.ErrorContext(
			request.Context(),
			"Failed to list users",
			"error", err,
		)

		writeAPIError(
			writer,
			request,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"An internal error occurred",
		)
		return
	}

	userResponses := make([]UserResponse, 0, len(users))
	for _, user := range users {
		userResponses = append(userResponses, toUserResponse(user))
	}

	writeJSON(writer, http.StatusOK, UserListResponse{
		Items:  userResponses,
		Limit:  limit,
		Offset: offset,
		Total:  total,
	})
}

// parseUserListParameters extracts and validates pagination parameters.
func parseUserListParameters(request *http.Request) (int, int, error) {
	const (
		defaultLimit = 20
		maxLimit     = 100
	)

	query := request.URL.Query()

	limit := defaultLimit
	if values, exists := query["limit"]; exists {
		if len(values) != 1 {
			return 0, 0, fmt.Errorf("limit must be specified only once")
		}

		parsedLimit, err := strconv.Atoi(values[0])
		if err != nil || parsedLimit < 1 || parsedLimit > maxLimit {
			return 0, 0, fmt.Errorf("limit must be between 1 and 100")
		}

		limit = parsedLimit
	}

	offset := 0
	if values, exists := query["offset"]; exists {
		if len(values) != 1 {
			return 0, 0, fmt.Errorf("offset must be specified only once")
		}

		parsedOffset, err := strconv.Atoi(values[0])
		if err != nil || parsedOffset < 0 {
			return 0, 0, fmt.Errorf("offset must be a non-negative integer")
		}

		offset = parsedOffset
	}

	return limit, offset, nil
}

func (server *Server) countUsers(
	writer http.ResponseWriter,
	request *http.Request,
) {
	_, _, err := parseUserListParameters(request)
	if err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	_, total, err := server.userService.List(
		request.Context(),
		service.ListUsersInput{
			Limit:  1,
			Offset: 0,
		},
	)
	if err != nil {
		if request.Method == http.MethodHead {
			if errors.Is(err, context.Canceled) ||
				errors.Is(request.Context().Err(), context.Canceled) {
				return
			}

			if errors.Is(err, context.DeadlineExceeded) ||
				errors.Is(request.Context().Err(), context.DeadlineExceeded) {
				writer.WriteHeader(http.StatusServiceUnavailable)
				return
			}
		} else if handleContextError(writer, request, err, http.StatusServiceUnavailable) {
			return
		}

		if errors.Is(err, service.ErrServiceUnavailable) {
			writer.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		server.logger.ErrorContext(
			request.Context(),
			"Failed to count users",
			"error", err,
		)

		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	writer.Header().Set("X-Total-Count", strconv.Itoa(total))
	writer.WriteHeader(http.StatusOK)
}
