package httpserver

import (
	"encoding/json"
	"net/http"

	"github.com/aurelienog/office-presence/internal/domain"
)

// writeJSON writes a JSON response with the given HTTP status code.
func writeJSON(
	writer http.ResponseWriter,
	statusCode int,
	response any,
) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(statusCode)

	_ = json.NewEncoder(writer).Encode(response)
}

// writeAPIError writes an error response following the API Error schema.
func writeAPIError(
	writer http.ResponseWriter,
	request *http.Request,
	statusCode int,
	code string,
	message string,
) {
	writeJSON(writer, statusCode, ErrorResponse{
		Code:      code,
		Message:   message,
		RequestID: getRequestIDFromContext(request.Context()),
		Details:   []map[string]any{},
	})
}

// toUserResponse converts a domain user into its API representation.
func toUserResponse(user domain.User) UserResponse {
	return UserResponse{
		ID:           user.ID,
		Username:     user.Username,
		Email:        user.Email,
		DisplayName:  user.DisplayName,
		RegisteredAt: user.RegisteredAt,
		UpdatedAt:    user.UpdatedAt,
	}
}
