package httpserver

import (
	"net/http/httptest"
	"strings"
	"testing"
)

type decodeJSONTestRequest struct {
	Username string `json:"username"`
}

func TestDecodeJSON(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		expectedError bool
	}{
		{
			name:          "valid JSON object",
			body:          `{"username":"ana"}`,
			expectedError: false,
		},
		{
			name:          "valid JSON object with trailing whitespace",
			body:          `{"username":"ana"}   `,
			expectedError: false,
		},
		{
			name:          "unknown field",
			body:          `{"username":"ana","extra":true}`,
			expectedError: true,
		},
		{
			name:          "malformed JSON",
			body:          `{"username":`,
			expectedError: true,
		},
		{
			name:          "empty body",
			body:          "",
			expectedError: true,
		},
		{
			name:          "null instead of JSON object",
			body:          `null`,
			expectedError: true,
		},
		{
			name:          "array instead of JSON object",
			body:          `[]`,
			expectedError: true,
		},
		{
			name:          "string instead of JSON object",
			body:          `"ana"`,
			expectedError: true,
		},
		{
			name:          "number instead of JSON object",
			body:          `123`,
			expectedError: true,
		},
		{
			name:          "multiple JSON values",
			body:          `{"username":"ana"} {"username":"bob"}`,
			expectedError: true,
		},
		{
			name:          "invalid data after JSON object",
			body:          `{"username":"ana"} invalid`,
			expectedError: true,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			request := httptest.NewRequest(
				"POST",
				"/registrations",
				strings.NewReader(testCase.body),
			)

			var decodedRequest decodeJSONTestRequest

			err := decodeJSON(request, &decodedRequest)

			if testCase.expectedError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			if decodedRequest.Username != "ana" {
				t.Errorf(
					"expected username %q, got %q",
					"ana",
					decodedRequest.Username,
				)
			}
		})
	}
}
