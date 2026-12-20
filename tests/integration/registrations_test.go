package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

type integrationAPIError struct {
	Code      string           `json:"code"`
	Message   string           `json:"message"`
	RequestID string           `json:"requestId"`
	Details   []map[string]any `json:"details"`
}

func TestRegistrationErrorResponses(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		contentType   string
		wantStatus    int
		wantErrorCode string
	}{
		{
			name:          "invalid JSON",
			body:          `{"username":`,
			contentType:   "application/json",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: "INVALID_REQUEST",
		},
		{
			name:          "unsupported content type",
			body:          `{"username":"integration.user"}`,
			contentType:   "text/plain",
			wantStatus:    http.StatusUnsupportedMediaType,
			wantErrorCode: "UNSUPPORTED_MEDIA_TYPE",
		},
		{
			name:          "invalid registration data",
			body:          `{"username":"ab","email":"invalid","displayName":"Test User"}`,
			contentType:   "application/json",
			wantStatus:    http.StatusUnprocessableEntity,
			wantErrorCode: "VALIDATION_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp(t, t.TempDir()+"/users.db")

			response := sendRegistrationRequest(
				t,
				app,
				tt.body,
				tt.contentType,
			)
			defer response.Body.Close()

			assertAPIErrorResponse(
				t,
				response,
				tt.wantStatus,
				tt.wantErrorCode,
			)
		})
	}
}

func TestRegistrationRejectsDuplicateUser(t *testing.T) {
	app := newTestApp(t, t.TempDir()+"/users.db")

	body := `{
		"username":"duplicate.user",
		"email":"duplicate@example.com",
		"displayName":"Duplicate User"
	}`

	firstResponse := sendRegistrationRequest(
		t,
		app,
		body,
		"application/json",
	)
	firstResponse.Body.Close()

	if firstResponse.StatusCode != http.StatusCreated {
		t.Fatalf("first registration status = %d, want %d",
			firstResponse.StatusCode, http.StatusCreated)
	}

	secondResponse := sendRegistrationRequest(
		t,
		app,
		body,
		"application/json",
	)
	defer secondResponse.Body.Close()

	assertAPIErrorResponse(
		t,
		secondResponse,
		http.StatusConflict,
		"USER_CONFLICT",
	)
}

func sendRegistrationRequest(
	t *testing.T,
	app *testApp,
	body string,
	contentType string,
) *http.Response {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		app.server.URL+"/registrations",
		bytes.NewBufferString(body),
	)
	if err != nil {
		t.Fatalf("create registration request: %v", err)
	}

	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send registration request: %v", err)
	}

	return response
}

func assertAPIErrorResponse(
	t *testing.T,
	response *http.Response,
	wantStatus int,
	wantCode string,
) {
	t.Helper()

	if response.StatusCode != wantStatus {
		t.Fatalf("HTTP status = %d, want %d",
			response.StatusCode, wantStatus)
	}

	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}

	var apiError integrationAPIError
	if err := json.NewDecoder(response.Body).Decode(&apiError); err != nil {
		t.Fatalf("decode API error response: %v", err)
	}

	if apiError.Code != wantCode {
		t.Errorf("error code = %q, want %q", apiError.Code, wantCode)
	}
	if apiError.Message == "" {
		t.Error("error message is empty")
	}
	if apiError.RequestID == "" {
		t.Error("requestId is empty")
	}
	if apiError.Details == nil {
		t.Error("details is missing or null")
	}
}
