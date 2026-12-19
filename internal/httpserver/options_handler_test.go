package httpserver

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOptionsUsers(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(
		&strings.Builder{},
		nil,
	))

	server := NewServer(nil, &healthCheckerStub{}, logger, 5*time.Second)

	request := httptest.NewRequest(
		http.MethodOptions,
		"/users",
		nil,
	)

	responseRecorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusNoContent {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusNoContent,
			responseRecorder.Code,
		)
	}

	expectedAllow := "GET, HEAD, OPTIONS"
	actualAllow := responseRecorder.Header().Get("Allow")

	if actualAllow != expectedAllow {
		t.Errorf(
			"expected Allow header %q, got %q",
			expectedAllow,
			actualAllow,
		)
	}

	if responseRecorder.Body.Len() != 0 {
		t.Errorf(
			"expected empty response body, got %q",
			responseRecorder.Body.String(),
		)
	}
}
