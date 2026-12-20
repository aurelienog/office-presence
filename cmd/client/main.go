package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/aurelienog/office-presence/pkg/apiclient"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 ||
		os.Args[1] == "--help" ||
		os.Args[1] == "-h" ||
		os.Args[1] == "help" {
		printHelp()
		return nil
	}

	serverURL, err := getServerURL()
	if err != nil {
		return err
	}

	client := apiclient.NewClient(serverURL)

	ctx := context.Background()

	switch os.Args[1] {
	case "health":
		return healthCheck(ctx, client, os.Args[2:])
	case "head-users":
		return headUsers(ctx, client, os.Args[2:])
	case "options-users":
		return optionsUsers(ctx, client, os.Args[2:])
	case "register":
		return registerUser(ctx, client, os.Args[2:])
	case "users":
		return listUsers(ctx, client, os.Args[2:])
	case "get":
		return getUser(ctx, client, os.Args[2:])
	case "replace":
		return replaceUser(ctx, client, os.Args[2:])
	case "update":
		return updateUser(ctx, client, os.Args[2:])
	case "unregister":
		return unregisterUser(ctx, client, os.Args[2:])
	default:
		return fmt.Errorf("unknown command %q", os.Args[1])
	}
}

func getServerURL() (string, error) {
	serverURL := os.Getenv("SERVER_URL")
	if serverURL == "" {
		serverURL = "http://localhost:8080"
	}

	parsedURL, err := url.Parse(serverURL)
	if err != nil {
		return "", fmt.Errorf("invalid SERVER_URL: %w", err)
	}

	if parsedURL.RawQuery != "" || parsedURL.ForceQuery {
		return "", fmt.Errorf("SERVER_URL must not contain a query")
	}

	if parsedURL.Path != "" && parsedURL.Path != "/" {
		return "", fmt.Errorf("SERVER_URL must not contain a path")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return "", fmt.Errorf("SERVER_URL must use http or https")
	}

	if parsedURL.Host == "" || parsedURL.Hostname() == "" {
		return "", fmt.Errorf("SERVER_URL must include a valid host")
	}

	if parsedURL.User != nil {
		return "", fmt.Errorf("SERVER_URL must not contain credentials")
	}

	if parsedURL.Fragment != "" {
		return "", fmt.Errorf("SERVER_URL must not contain a fragment")
	}

	if strings.ContainsAny(serverURL, " \t\r\n") {
		return "", fmt.Errorf("SERVER_URL must not contain whitespace")
	}

	return strings.TrimRight(serverURL, "/"), nil
}

func printHelp() {
	fmt.Print(`Usage: client <command> [options]

Available commands:
  health          Check server and database health
  register        Register a new user
  users           List users (supports --limit and --offset)
  head-users      Count users without retrieving their data
  options-users   Show allowed methods for /users
  get             Retrieve a user (--user-id)
  replace         Replace a user (--user-id and --file)
  update          Partially update a user (--user-id and --display-name)
  unregister      Delete a user (--user-id)

Environment:
  SERVER_URL      API base URL (default: http://localhost:8080)

Use "client --help" to show this help.
`)
}
