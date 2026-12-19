package httpserver

import "net/http"

// optionsUsers handles OPTIONS requests for the users resource.
func (server *Server) optionsUsers(
	writer http.ResponseWriter,
	request *http.Request,
) {
	writer.Header().Set("Allow", "GET, HEAD, OPTIONS")
	writer.WriteHeader(http.StatusNoContent)
}
