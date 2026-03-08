package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage tenant users",
}

var userListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List users",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/tenantservice/v1/users", query)
		}

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/users", query)
		if err != nil {
			return fmt.Errorf("listing users: %w", err)
		}
		defer resp.Body.Close()

		var result client.PaginatedResponse[map[string]any]
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		columns := []output.Column{
			{Header: "CODE"},
			{Header: "EMAIL"},
			{Header: "FIRST NAME"},
			{Header: "LAST NAME"},
			{Header: "STATUS"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["code"]),
				str(item["email"]),
				str(item["firstName"]),
				str(item["lastName"]),
				str(item["status"]),
			})
		}

		output.PrintTable(columns, rows)

		if result.NextPageToken != "" {
			output.PrintMessage("\nMore results available. Use --page-size to fetch more.")
		}

		return nil
	},
}

var userGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get user details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		expand, _ := cmd.Flags().GetString("expand")
		query := url.Values{}
		if expand != "" {
			query.Set("expand", expand)
		}

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/users/"+args[0], query)
		if err != nil {
			return fmt.Errorf("getting user: %w", err)
		}
		defer resp.Body.Close()

		var result map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("User Details")
		output.PrintMessage("────────────")
		for _, field := range []struct{ label, key string }{
			{"Code", "code"},
			{"Email", "email"},
			{"First Name", "firstName"},
			{"Last Name", "lastName"},
			{"Status", "status"},
			{"Organization", "organizationId"},
			{"Created", "createdAt"},
			{"Updated", "updatedAt"},
		} {
			if v, ok := result[field.key]; ok && v != nil {
				output.PrintMessage("  %-14s %v", field.label+":", v)
			}
		}

		return nil
	},
}

var userInviteCmd = &cobra.Command{
	Use:   "invite <email>",
	Short: "Invite a user",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		roles, _ := cmd.Flags().GetStringSlice("roles")
		orgID, _ := cmd.Flags().GetString("organization-id")

		body := map[string]any{
			"email":     args[0],
			"roleCodes": roles,
		}
		if orgID != "" {
			body["organizationId"] = orgID
		}

		resp, err := apiClient.Post(context.Background(), "/tenantservice/v1/users/invites", body)
		if err != nil {
			return fmt.Errorf("inviting user: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Invitation sent to %s.", args[0])
		return nil
	},
}

var userInviteListCmd = &cobra.Command{
	Use:   "invite-list",
	Short: "List pending invitations",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/tenantservice/v1/users/invites", query)
		}

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/users/invites", query)
		if err != nil {
			return fmt.Errorf("listing invites: %w", err)
		}
		defer resp.Body.Close()

		var result client.PaginatedResponse[map[string]any]
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		columns := []output.Column{
			{Header: "ID"},
			{Header: "EMAIL"},
			{Header: "STATUS"},
			{Header: "CREATED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["id"]),
				str(item["email"]),
				str(item["status"]),
				str(item["createdAt"]),
			})
		}

		output.PrintTable(columns, rows)
		return nil
	},
}

var userEnableCmd = &cobra.Command{
	Use:   "enable <id>",
	Short: "Enable a user",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/tenantservice/v1/users/"+args[0]+"/enable", nil)
		if err != nil {
			return fmt.Errorf("enabling user: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("User %s enabled.", args[0])
		return nil
	},
}

var userDisableCmd = &cobra.Command{
	Use:   "disable <id>",
	Short: "Disable a user",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/tenantservice/v1/users/"+args[0]+"/disable", nil)
		if err != nil {
			return fmt.Errorf("disabling user: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("User %s disabled.", args[0])
		return nil
	},
}

var userDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a user",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/tenantservice/v1/users/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting user: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "id": args[0]})
		}

		output.PrintMessage("User %s deleted.", args[0])
		return nil
	},
}

var userInviteDeleteCmd = &cobra.Command{
	Use:   "invite-delete <id>",
	Short: "Delete an invitation",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/tenantservice/v1/users/invites/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting invite: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "id": args[0]})
		}

		output.PrintMessage("Invitation %s deleted.", args[0])
		return nil
	},
}

func init() {
	addStandardListFlags(userListCmd)

	userGetCmd.Flags().String("expand", "", "Expand nested fields")

	userInviteCmd.Flags().StringSlice("roles", nil, "Role codes to assign (comma-separated)")
	userInviteCmd.Flags().String("organization-id", "", "Organization ID")

	addStandardListFlags(userInviteListCmd)

	userCmd.AddCommand(userListCmd)
	userCmd.AddCommand(userGetCmd)
	userCmd.AddCommand(userInviteCmd)
	userCmd.AddCommand(userInviteListCmd)
	userCmd.AddCommand(userInviteDeleteCmd)
	userCmd.AddCommand(userEnableCmd)
	userCmd.AddCommand(userDisableCmd)
	userCmd.AddCommand(userDeleteCmd)
	rootCmd.AddCommand(userCmd)
}
