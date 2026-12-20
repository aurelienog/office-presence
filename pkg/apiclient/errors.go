package apiclient

import "fmt"

// APIError represents an error returned by the API.
type APIError struct {
	StatusCode int              `json:"-"`
	Code       string           `json:"code"`
	Message    string           `json:"message"`
	RequestID  string           `json:"requestId"`
	Details    []map[string]any `json:"details"`
}

// Error implements the error interface.
func (apiError *APIError) Error() string {
	return fmt.Sprintf(
		"API error %d (%s): %s [requestId: %s]",
		apiError.StatusCode,
		apiError.Code,
		apiError.Message,
		apiError.RequestID,
	)
}
