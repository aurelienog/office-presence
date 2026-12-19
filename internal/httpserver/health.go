package httpserver

import (
	"context"
	"net/http"
	"time"
)

// HealthChecker checks whether the persistence layer is available.
type HealthChecker interface {
	PingContext(ctx context.Context) error
}

// getHealth handles requests to check the application health.
func (server *Server) getHealth(
	writer http.ResponseWriter,
	request *http.Request,
) {
	if err := server.healthChecker.PingContext(request.Context()); err != nil {
		if handleContextError(
			writer,
			request,
			err,
			http.StatusServiceUnavailable,
		) {
			return
		}

		server.logger.ErrorContext(
			request.Context(),
			"Health check failed",
			"error", err,
		)

		writeAPIError(
			writer,
			request,
			http.StatusServiceUnavailable,
			"SERVICE_UNAVAILABLE",
			"The persistence layer is unavailable",
		)
		return
	}

	writeJSON(
		writer,
		http.StatusOK,
		HealthResponse{
			Status:   "ok",
			Database: "ok",
			Time:     time.Now().UTC(),
		},
	)
}
