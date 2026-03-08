package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"eisapi/internal/auth"
	"eisapi/internal/client"
	"eisapi/internal/config"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var workspaceCmd = &cobra.Command{
	Use:   "workspace",
	Short: "Manage workspaces",
	Aliases: []string{"ws"},
}

var workspaceListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available workspaces",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient("authservice")
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/authservice/v1/workspaces", nil)
		if err != nil {
			return fmt.Errorf("listing workspaces: %w", err)
		}
		defer resp.Body.Close()

		var result struct {
			Workspaces []map[string]any `json:"workspaces"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		columns := []output.Column{
			{Header: "NAME"},
			{Header: "SLUG"},
			{Header: "TENANT"},
			{Header: "DEFAULT"},
			{Header: "DISABLED"},
		}

		var rows [][]string
		for _, ws := range result.Workspaces {
			rows = append(rows, []string{
				str(ws["name"]),
				str(ws["slug"]),
				str(ws["tenantName"]),
				str(ws["isDefault"]),
				str(ws["isDisabled"]),
			})
		}

		output.PrintTable(columns, rows)
		return nil
	},
}

var workspaceSwitchCmd = &cobra.Command{
	Use:   "switch <slug>",
	Short: "Switch to a different workspace",
	Aliases: []string{"use"},
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, ctxName, err := config.CurrentContext(contextName)
		if err != nil {
			return err
		}

		store := auth.NewTokenStore()
		tokens, err := store.Load(ctxName)
		if err != nil || tokens == nil {
			return fmt.Errorf("not authenticated. Run 'eisapi login' first")
		}

		apiClient, err := newServiceClient("authservice")
		if err != nil {
			return err
		}

		body := map[string]string{
			"username":        tokens.Username,
			"targetWorkspace": args[0],
		}

		resp, err := apiClient.Post(context.Background(), "/authservice/v1/workspaces/switch", body)
		if err != nil {
			return fmt.Errorf("switching workspace: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		// Update stored access token
		if newToken, ok := result["accessToken"].(string); ok && newToken != "" {
			expiry, _ := auth.ParseJWTExpiry(newToken)
			tokens.AccessToken = newToken
			tokens.ExpiresAt = expiry
			if err := store.Save(ctxName, tokens); err != nil {
				return fmt.Errorf("saving new token: %w", err)
			}
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{
				"status":    "switched",
				"workspace": args[0],
				"context":   ctxName,
			})
		}

		output.PrintMessage("Switched to workspace %q in context %q.", args[0], ctx.Tenant)
		return nil
	},
}

func init() {
	workspaceCmd.AddCommand(workspaceListCmd)
	workspaceCmd.AddCommand(workspaceSwitchCmd)
	rootCmd.AddCommand(workspaceCmd)
}
