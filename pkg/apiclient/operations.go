package apiclient

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

// Health retrieves the API health status.
func (client *Client) Health(ctx context.Context) (HealthResponse, error) {
	var response HealthResponse

	err := client.do(
		ctx,
		http.MethodGet,
		"/health",
		nil,
		&response,
	)
	if err != nil {
		return HealthResponse{}, fmt.Errorf("get API health: %w", err)
	}

	return response, nil
}

// HeadUsers retrieves the total number of registered users.
func (client *Client) HeadUsers(ctx context.Context) (int, error) {
	response, err := client.send(
		ctx,
		http.MethodHead,
		"/users",
		nil,
	)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK ||
		response.StatusCode >= http.StatusMultipleChoices {
		return 0, fmt.Errorf("count users: API returned HTTP %d", response.StatusCode)
	}

	totalHeader := response.Header.Get("X-Total-Count")
	if totalHeader == "" {
		return 0, fmt.Errorf("count users: missing X-Total-Count header")
	}

	total, err := strconv.Atoi(totalHeader)
	if err != nil || total < 0 {
		return 0, fmt.Errorf("count users: invalid X-Total-Count header %q", totalHeader)
	}

	return total, nil
}

// OptionsUsers retrieves the allowed HTTP methods for the users resource.
func (client *Client) OptionsUsers(ctx context.Context) (string, error) {
	response, err := client.send(
		ctx,
		http.MethodOptions,
		"/users",
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("get allowed user methods: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		return "", fmt.Errorf(
			"get allowed user methods: expected HTTP %d, got HTTP %d",
			http.StatusNoContent,
			response.StatusCode,
		)
	}

	allow := response.Header.Get("Allow")
	if allow == "" {
		return "", fmt.Errorf("get allowed user methods: missing Allow header")
	}

	return allow, nil
}
