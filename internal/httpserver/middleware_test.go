package httpserver

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func TestRequestIDMiddleware(t *testing.T) {
	var logOutput bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logOutput, nil))

	var requestIDsFromContext []string
	var requestIDsFromHeaders []string

	handler := requestIDMiddleware(
		logger,
		http.HandlerFunc(func(
			writer http.ResponseWriter,
			request *http.Request,
		) {
			requestID := getRequestIDFromContext(request.Context())
			requestIDsFromContext = append(requestIDsFromContext, requestID)
		}),
	)

	for range 2 {
		request := httptest.NewRequest(
			http.MethodGet,
			"/health",
			nil,
		)
		responseRecorder := httptest.NewRecorder()

		handler.ServeHTTP(responseRecorder, request)

		requestID := responseRecorder.Header().Get("X-Request-ID")

		if requestID == "" {
			t.Fatal("expected X-Request-ID response header, got empty string")
		}

		if _, err := uuid.Parse(requestID); err != nil {
			t.Errorf("expected a valid UUID, got %q", requestID)
		}

		requestIDsFromHeaders = append(requestIDsFromHeaders, requestID)
	}

	if len(requestIDsFromContext) != 2 {
		t.Fatalf(
			"expected 2 request IDs in context, got %d",
			len(requestIDsFromContext),
		)
	}

	for index, requestID := range requestIDsFromContext {
		if requestID == "" {
			t.Error("expected request ID in context, got empty string")
		}

		if requestIDsFromHeaders[index] != requestID {
			t.Errorf(
				"expected header request ID %q, got %q",
				requestID,
				requestIDsFromHeaders[index],
			)
		}
	}

	if requestIDsFromContext[0] == requestIDsFromContext[1] {
		t.Error("expected a different request ID for each request")
	}

	var logEntries []map[string]any

	decoder := json.NewDecoder(&logOutput)

	for {
		var logEntry map[string]any

		if err := decoder.Decode(&logEntry); err != nil {
			break
		}

		logEntries = append(logEntries, logEntry)
	}

	if len(logEntries) != 2 {
		t.Fatalf("expected 2 log entries, got %d", len(logEntries))
	}

	for index, logEntry := range logEntries {
		if logEntry["request_id"] != requestIDsFromContext[index] {
			t.Errorf(
				"expected log request ID %q, got %v",
				requestIDsFromContext[index],
				logEntry["request_id"],
			)
		}

		if logEntry["method"] != http.MethodGet {
			t.Errorf("expected method GET, got %v", logEntry["method"])
		}

		if logEntry["path"] != "/health" {
			t.Errorf("expected path /health, got %v", logEntry["path"])
		}
	}
}
