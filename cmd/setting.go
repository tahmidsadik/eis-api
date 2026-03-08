package cmd

import (
	"context"
	"fmt"
	"net/url"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var settingCmd = &cobra.Command{
	Use:   "setting",
	Short: "Manage settings (user and tenant level)",
}

var settingGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get settings",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		scope, _ := cmd.Flags().GetString("scope")
		keys, _ := cmd.Flags().GetString("keys")

		if keys == "" {
			return fmt.Errorf("--keys is required (comma-separated)")
		}

		path := fmt.Sprintf("/tenantservice/v1/settings/%s", scope)
		query := url.Values{"keys": {keys}}

		resp, err := apiClient.Get(context.Background(), path, query)
		if err != nil {
			return fmt.Errorf("getting settings: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Settings (%s)", scope)
		output.PrintMessage("──────────────")
		for k, v := range result {
			output.PrintMessage("  %-20s %v", k+":", v)
		}
		return nil
	},
}

var settingSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set a setting",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		scope, _ := cmd.Flags().GetString("scope")
		key, _ := cmd.Flags().GetString("key")
		value, _ := cmd.Flags().GetString("value")

		if key == "" || value == "" {
			return fmt.Errorf("--key and --value are required")
		}

		path := fmt.Sprintf("/tenantservice/v1/settings/%s", scope)
		body := map[string]string{"key": key, "value": value}

		resp, err := apiClient.Post(context.Background(), path, body)
		if err != nil {
			return fmt.Errorf("setting value: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "set", "scope": scope, "key": key})
		}

		output.PrintMessage("Setting %s=%s (%s scope) saved.", key, value, scope)
		return nil
	},
}

func init() {
	settingGetCmd.Flags().String("scope", "tenant", "Scope: user or tenant")
	settingGetCmd.Flags().String("keys", "", "Comma-separated setting keys (required)")

	settingSetCmd.Flags().String("scope", "tenant", "Scope: user or tenant")
	settingSetCmd.Flags().String("key", "", "Setting key (required)")
	settingSetCmd.Flags().String("value", "", "Setting value (required)")

	settingCmd.AddCommand(settingGetCmd)
	settingCmd.AddCommand(settingSetCmd)
	rootCmd.AddCommand(settingCmd)
}
