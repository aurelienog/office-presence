package apiclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Register registers a new user.
func (client *Client) Register(
	ctx context.Context,
	input RegisterUserRequest,
) (User, error) {
	var user User

	err := client.do(
		ctx,
		http.MethodPost,
		"/registrations",
		input,
		&user,
	)
	if err != nil {
		return User{}, fmt.Errorf("register user: %w", err)
	}

	return user, nil
}

// List retrieves registered users with pagination.
func (client *Client) List(
	ctx context.Context,
	limit int,
	offset int,
) (ListUsersResponse, error) {
	var response ListUsersResponse

	path := fmt.Sprintf(
		"/users?limit=%s&offset=%s",
		url.QueryEscape(strconv.Itoa(limit)),
		url.QueryEscape(strconv.Itoa(offset)),
	)

	err := client.do(
		ctx,
		http.MethodGet,
		path,
		nil,
		&response,
	)
	if err != nil {
		return ListUsersResponse{}, fmt.Errorf("list users: %w", err)
	}

	return response, nil
}

// Get retrieves a user by ID.
func (client *Client) Get(
	ctx context.Context,
	userID string,
) (User, error) {
	var user User

	err := client.do(
		ctx,
		http.MethodGet,
		"/users/"+url.PathEscape(userID),
		nil,
		&user,
	)
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}

	return user, nil
}

// Replace replaces all editable fields of a user.
func (client *Client) Replace(
	ctx context.Context,
	userID string,
	input ReplaceUserRequest,
) (User, error) {
	var user User

	err := client.do(
		ctx,
		http.MethodPut,
		"/users/"+url.PathEscape(userID),
		input,
		&user,
	)
	if err != nil {
		return User{}, fmt.Errorf("replace user: %w", err)
	}

	return user, nil
}

// Patch partially updates a user.
func (client *Client) Patch(
	ctx context.Context,
	userID string,
	input PatchUserRequest,
) (User, error) {
	var user User

	err := client.do(
		ctx,
		http.MethodPatch,
		"/users/"+url.PathEscape(userID),
		input,
		&user,
	)
	if err != nil {
		return User{}, fmt.Errorf("update user: %w", err)
	}

	return user, nil
}

// Delete unregisters a user.
func (client *Client) Delete(
	ctx context.Context,
	userID string,
) error {
	err := client.do(
		ctx,
		http.MethodDelete,
		"/users/"+url.PathEscape(userID),
		nil,
		nil,
	)
	if err != nil {
		return fmt.Errorf("unregister user: %w", err)
	}

	return nil
}
