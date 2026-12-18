package httpserver

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

// contextKey is a private type used for request context values.
type contextKey struct{}

var requestIDContextKey contextKey

// getRequestIDFromContext returns the request ID stored in the context.
func getRequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDContextKey).(string)
	return requestID
}

// requestIDMiddleware assigns a unique ID to each incoming request.
func requestIDMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter,
		request *http.Request,
	) {
		requestID := uuid.NewString()

		ctx := context.WithValue(
			request.Context(),
			requestIDContextKey,
			requestID,
		)

		request = request.WithContext(ctx)

		writer.Header().Set("X-Request-ID", requestID)

		logger.InfoContext(
			request.Context(),
			"HTTP request received",
			"request_id", requestID,
			"method", request.Method,
			"path", request.URL.Path,
		)

		next.ServeHTTP(writer, request)
	})
}
