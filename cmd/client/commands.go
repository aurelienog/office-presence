package main

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/aurelienog/office-presence/pkg/apiclient"
)

func registerUser(
	ctx context.Context,
	client *apiclient.Client,
	args []string,
) error {
	flags := flag.NewFlagSet("register", flag.ContinueOnError)
	filePath := flags.String("file", "", "Path to user JSON file")

	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateNoExtraArguments(flags); err != nil {
		return err
	}
	if strings.TrimSpace(*filePath) == "" {
		return fmt.Errorf("register requires --file")
	}

	var input apiclient.RegisterUserRequest
	if err := readJSONFile(*filePath, &input); err != nil {
		return err
	}

	user, err := client.Register(ctx, input)
	if err != nil {
		return err
	}

	return printJSON(user)
}

func listUsers(
	ctx context.Context,
	client *apiclient.Client,
	args []string,
) error {
	flags := flag.NewFlagSet("users", flag.ContinueOnError)
	limit := flags.Int("limit", 20, "Maximum number of users")
	offset := flags.Int("offset", 0, "Number of users to skip")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if err := validateNoExtraArguments(flags); err != nil {
		return err
	}

	users, err := client.List(ctx, *limit, *offset)
	if err != nil {
		return err
	}

	return printJSON(users)
}

func getUser(
	ctx context.Context,
	client *apiclient.Client,
	args []string,
) error {
	flags := flag.NewFlagSet("get", flag.ContinueOnError)
	userID := flags.String("user-id", "", "User ID")

	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateNoExtraArguments(flags); err != nil {
		return err
	}
	if strings.TrimSpace(*userID) == "" {
		return fmt.Errorf("get requires --user-id")
	}

	user, err := client.Get(ctx, *userID)
	if err != nil {
		return err
	}

	return printJSON(user)
}

func replaceUser(
	ctx context.Context,
	client *apiclient.Client,
	args []string,
) error {
	flags := flag.NewFlagSet("replace", flag.ContinueOnError)
	userID := flags.String("user-id", "", "User ID")
	filePath := flags.String("file", "", "Path to user JSON file")

	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateNoExtraArguments(flags); err != nil {
		return err
	}
	if strings.TrimSpace(*userID) == "" || strings.TrimSpace(*filePath) == "" {
		return fmt.Errorf("replace requires --user-id and --file")
	}

	var input apiclient.ReplaceUserRequest
	if err := readJSONFile(*filePath, &input); err != nil {
		return err
	}

	user, err := client.Replace(ctx, *userID, input)
	if err != nil {
		return err
	}

	return printJSON(user)
}

func updateUser(
	ctx context.Context,
	client *apiclient.Client,
	args []string,
) error {
	flags := flag.NewFlagSet("update", flag.ContinueOnError)
	userID := flags.String("user-id", "", "User ID")
	displayName := flags.String("display-name", "", "New display name")

	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateNoExtraArguments(flags); err != nil {
		return err
	}
	if strings.TrimSpace(*userID) == "" {
		return fmt.Errorf("update requires --user-id")
	}
	if strings.TrimSpace(*displayName) == "" {
		return fmt.Errorf("update requires --display-name")
	}

	input := apiclient.PatchUserRequest{
		DisplayName: displayName,
	}

	user, err := client.Patch(ctx, *userID, input)
	if err != nil {
		return err
	}

	return printJSON(user)
}

func unregisterUser(
	ctx context.Context,
	client *apiclient.Client,
	args []string,
) error {
	flags := flag.NewFlagSet("unregister", flag.ContinueOnError)
	userID := flags.String("user-id", "", "User ID")

	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateNoExtraArguments(flags); err != nil {
		return err
	}
	if strings.TrimSpace(*userID) == "" {
		return fmt.Errorf("unregister requires --user-id")
	}

	if err := client.Delete(ctx, *userID); err != nil {
		return err
	}

	fmt.Println("User successfully unregistered.")
	return nil
}

func validateNoExtraArguments(flags *flag.FlagSet) error {
	if extraArguments := flags.Args(); len(extraArguments) > 0 {
		return fmt.Errorf(
			"unexpected positional arguments: %s",
			strings.Join(extraArguments, " "),
		)
	}

	return nil
}

func healthCheck(
	ctx context.Context,
	client *apiclient.Client,
	args []string,
) error {
	flags := flag.NewFlagSet("health", flag.ContinueOnError)

	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateNoExtraArguments(flags); err != nil {
		return err
	}

	health, err := client.Health(ctx)
	if err != nil {
		return err
	}

	return printJSON(health)
}

func headUsers(
	ctx context.Context,
	client *apiclient.Client,
	args []string,
) error {
	flags := flag.NewFlagSet("head-users", flag.ContinueOnError)

	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateNoExtraArguments(flags); err != nil {
		return err
	}

	total, err := client.HeadUsers(ctx)
	if err != nil {
		return err
	}

	return printJSON(map[string]int{
		"total": total,
	})
}

func optionsUsers(
	ctx context.Context,
	client *apiclient.Client,
	args []string,
) error {
	flags := flag.NewFlagSet("options-users", flag.ContinueOnError)

	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateNoExtraArguments(flags); err != nil {
		return err
	}

	allow, err := client.OptionsUsers(ctx)
	if err != nil {
		return err
	}

	return printJSON(map[string]string{
		"allow": allow,
	})
}
