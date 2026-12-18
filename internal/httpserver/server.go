package httpserver

import (
	"net/http"

	"github.com/aurelienog/office-presence/internal/service"
)

// Server handles HTTP requests for the office presence API.
type Server struct {
	userService service.UserService
}

// NewServer creates a new HTTP server with its required dependencies.
func NewServer(userService service.UserService) *Server {
	return &Server{
		userService: userService,
	}
}

// Handler returns the HTTP handler configured with the API routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	return mux
}
