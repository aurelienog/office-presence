package httpserver

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// readJSONObject reads a request body and validates that it contains
// exactly one JSON object.
func readJSONObject(request *http.Request) (json.RawMessage, error) {
	decoder := json.NewDecoder(request.Body)

	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("request body is empty")
		}

		return nil, fmt.Errorf("invalid JSON body: %w", err)
	}

	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' {
		return nil, fmt.Errorf("request body must be a JSON object")
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, fmt.Errorf("request body must contain only one JSON value")
		}

		return nil, fmt.Errorf("invalid trailing data: %w", err)
	}

	return raw, nil
}

// decodeJSON decodes a JSON object request body into destination.
// It rejects unknown fields, empty bodies and trailing JSON values.
func decodeJSON(request *http.Request, destination any) error {
	raw, err := readJSONObject(request)
	if err != nil {
		return err
	}

	objectDecoder := json.NewDecoder(bytes.NewReader(raw))
	objectDecoder.DisallowUnknownFields()

	if err := objectDecoder.Decode(destination); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}

	return nil
}

// decodePatchJSON decodes a PATCH request and rejects unknown fields and null values.
func decodePatchJSON(request *http.Request, destination *UserPatchRequest) error {
	raw, err := readJSONObject(request)
	if err != nil {
		return err
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return fmt.Errorf("invalid JSON object: %w", err)
	}

	allowedFields := map[string]struct{}{
		"username":    {},
		"email":       {},
		"displayName": {},
	}

	for field, value := range fields {
		if _, exists := allowedFields[field]; !exists {
			return fmt.Errorf("unknown field %q", field)
		}

		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return fmt.Errorf("field %q cannot be null", field)
		}
	}

	if err := json.Unmarshal(raw, destination); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}

	return nil
}
