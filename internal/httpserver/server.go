package httpserver

import (
	"log/slog"
	"net/http"

	"github.com/aurelienog/office-presence/internal/service"
)

// Server handles HTTP requests for the office presence API.
type Server struct {
	userService   service.UserService
	healthChecker HealthChecker
	logger        *slog.Logger
}

// NewServer creates a new HTTP server with its required dependencies.
func NewServer(
	userService service.UserService,
	healthChecker HealthChecker,
	logger *slog.Logger,
) *Server {
	return &Server{
		userService:   userService,
		healthChecker: healthChecker,
		logger:        logger,
	}
}

// Handler returns the HTTP handler configured with the API routes.
func (server *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	server.registerRoutes(mux)

	return requestIDMiddleware(server.logger, mux)
}

// registerRoutes registers all API routes.
func (server *Server) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /registrations", server.registerUser)
	mux.HandleFunc("GET /users", server.listUsers)
	mux.HandleFunc("HEAD /users", server.countUsers)
	mux.HandleFunc("OPTIONS /users", server.optionsUsers)
	mux.HandleFunc("GET /users/{userId}", server.getUserByID)
	mux.HandleFunc("PUT /users/{userId}", server.replaceUser)
	mux.HandleFunc("PATCH /users/{userId}", server.patchUser)
	mux.HandleFunc("DELETE /users/{userId}", server.deleteUser)
	mux.HandleFunc("GET /health", server.getHealth)
}
