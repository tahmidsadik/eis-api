package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var orgInvCmd = &cobra.Command{
	Use:     "org-invitation",
	Short:   "Manage organization invitations",
	Aliases: []string{"org-inv"},
}

var orgInvListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List organization invitations",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/tenantservice/v1/invitations/organizations", query)
		}

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/invitations/organizations", query)
		if err != nil {
			return fmt.Errorf("listing org invitations: %w", err)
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

var orgInvInviteCmd = &cobra.Command{
	Use:   "invite <email>",
	Short: "Invite an organization",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		roles, _ := cmd.Flags().GetStringSlice("roles")
		body := map[string]any{
			"email":     args[0],
			"roleCodes": roles,
		}

		resp, err := apiClient.Post(context.Background(), "/tenantservice/v1/invitations/organizations", body)
		if err != nil {
			return fmt.Errorf("inviting organization: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Organization invitation sent to %s.", args[0])
		return nil
	},
}

var orgInvReinviteCmd = &cobra.Command{
	Use:   "reinvite",
	Short: "Re-invite an organization",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		id, _ := cmd.Flags().GetString("id")
		email, _ := cmd.Flags().GetString("email")

		if id == "" || email == "" {
			return fmt.Errorf("--id and --email are required")
		}

		body := map[string]any{
			"id":    id,
			"email": email,
		}

		resp, err := apiClient.Patch(context.Background(), "/tenantservice/v1/invitations/organizations", body)
		if err != nil {
			return fmt.Errorf("re-inviting organization: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Re-invitation sent to %s.", email)
		return nil
	},
}

var orgInvDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an organization invitation",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/tenantservice/v1/invitations/organizations/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting org invitation: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "id": args[0]})
		}

		output.PrintMessage("Organization invitation %s deleted.", args[0])
		return nil
	},
}

func init() {
	addStandardListFlags(orgInvListCmd)
	orgInvInviteCmd.Flags().StringSlice("roles", nil, "Role codes to assign")
	orgInvReinviteCmd.Flags().String("id", "", "Invitation ID (required)")
	orgInvReinviteCmd.Flags().String("email", "", "Email (required)")

	orgInvCmd.AddCommand(orgInvListCmd)
	orgInvCmd.AddCommand(orgInvInviteCmd)
	orgInvCmd.AddCommand(orgInvReinviteCmd)
	orgInvCmd.AddCommand(orgInvDeleteCmd)
	rootCmd.AddCommand(orgInvCmd)
}
