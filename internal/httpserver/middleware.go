package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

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

// requestTimeoutMiddleware limits the time available to process an HTTP request.
func requestTimeoutMiddleware(
	timeout time.Duration,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter,
		request *http.Request,
	) {
		ctx, cancel := context.WithTimeout(
			request.Context(),
			timeout,
		)
		defer cancel()

		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}
