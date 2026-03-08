package cmd

import (
	"context"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var statusTransitionCmd = &cobra.Command{
	Use:     "status-transition",
	Short:   "Manage status transition rules",
	Aliases: []string{"st"},
}

var stListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List status transition rules",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner("/insuranceservice/v1/status-transitions/rules", []output.Column{
		{Header: "CODE"},
		{Header: "NAME"},
		{Header: "FROM"},
		{Header: "TO"},
	}, []string{"code", "name", "fromStatus", "toStatus"}),
}

var stGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get status transition rule",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner("/insuranceservice/v1/status-transitions/rules"),
}

var stCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a status transition rule",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"code":        "code",
			"name":        "name",
			"from-status": "fromStatus",
			"to-status":   "toStatus",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/status-transitions/rules", body)
		if err != nil {
			return fmt.Errorf("creating status transition rule: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Status transition rule created: %s", str(result["code"]))
		return nil
	},
}

var stUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a status transition rule",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"name":        "name",
			"from-status": "fromStatus",
			"to-status":   "toStatus",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/status-transitions/rules/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating status transition rule: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Status transition rule %s updated.", args[0])
		return nil
	},
}

var stDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a status transition rule",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner("/insuranceservice/v1/status-transitions/rules", "status transition rule"),
}

func init() {
	addStandardListFlags(stListCmd)

	stCreateCmd.Flags().String("code", "", "Rule code")
	stCreateCmd.Flags().String("name", "", "Rule name")
	stCreateCmd.Flags().String("from-status", "", "From status")
	stCreateCmd.Flags().String("to-status", "", "To status")

	stUpdateCmd.Flags().String("name", "", "Rule name")
	stUpdateCmd.Flags().String("from-status", "", "From status")
	stUpdateCmd.Flags().String("to-status", "", "To status")

	statusTransitionCmd.AddCommand(stListCmd)
	statusTransitionCmd.AddCommand(stGetCmd)
	statusTransitionCmd.AddCommand(stCreateCmd)
	statusTransitionCmd.AddCommand(stUpdateCmd)
	statusTransitionCmd.AddCommand(stDeleteCmd)
	rootCmd.AddCommand(statusTransitionCmd)
}
