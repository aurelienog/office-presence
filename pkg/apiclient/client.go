package apiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client communicates with the office presence HTTP API.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates an API client for the given server URL.
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// do sends an HTTP request and decodes its response.
func (client *Client) do(
	ctx context.Context,
	method string,
	path string,
	requestBody any,
	responseBody any,
) error {
	var body bytes.Buffer

	if requestBody != nil {
		if err := json.NewEncoder(&body).Encode(requestBody); err != nil {
			return fmt.Errorf("encode request body: %w", err)
		}
	}

	request, err := http.NewRequestWithContext(
		ctx,
		method,
		client.baseURL+path,
		&body,
	)
	if err != nil {
		return fmt.Errorf("create HTTP request: %w", err)
	}

	request.Header.Set("Accept", "application/json")

	if requestBody != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := client.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("send HTTP request: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK ||
		response.StatusCode >= http.StatusMultipleChoices {
		var apiError APIError

		if err := json.NewDecoder(response.Body).Decode(&apiError); err != nil {
			return fmt.Errorf("API returned HTTP %d", response.StatusCode)
		}

		apiError.StatusCode = response.StatusCode
		return &apiError
	}

	if responseBody == nil || response.StatusCode == http.StatusNoContent {
		return nil
	}

	if err := json.NewDecoder(response.Body).Decode(responseBody); err != nil {
		return fmt.Errorf("decode API response: %w", err)
	}

	return nil
}
