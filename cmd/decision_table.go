package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var decisionTableCmd = &cobra.Command{
	Use:     "decision-table",
	Short:   "Manage decision tables",
	Aliases: []string{"dt"},
}

var dtListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List decision tables",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/processmanager/v1/decision-tables", query)
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/decision-tables", query)
		if err != nil {
			return fmt.Errorf("listing decision tables: %w", err)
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
			{Header: "NAME"},
			{Header: "STATUS"},
			{Header: "CREATED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["code"]),
				str(item["name"]),
				str(item["status"]),
				str(item["createdAt"]),
			})
		}

		output.PrintTable(columns, rows)
		if result.NextPageToken != "" {
			output.PrintMessage("\nMore results available. Use --page-size to fetch more.")
		}
		return nil
	},
}

var dtGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get decision table details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/decision-tables/"+args[0], nil)
		if err != nil {
			return fmt.Errorf("getting decision table: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Decision Table Details")
		output.PrintMessage("──────────────────────")
		for _, field := range []struct{ label, key string }{
			{"Code", "code"},
			{"Name", "name"},
			{"Status", "status"},
			{"Description", "description"},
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

var dtCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a decision table",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"code":        "code",
			"name":        "name",
			"description": "description",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/processmanager/v1/decision-tables", body)
		if err != nil {
			return fmt.Errorf("creating decision table: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Decision table created: %s", str(result["code"]))
		return nil
	},
}

var dtUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a decision table",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"name":        "name",
			"description": "description",
			"status":      "status",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), "/processmanager/v1/decision-tables/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating decision table: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Decision table %s updated.", args[0])
		return nil
	},
}

var dtVersionsCmd = &cobra.Command{
	Use:   "versions <code>",
	Short: "List decision table versions",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/decision-tables/"+args[0]+"/versions", nil)
		if err != nil {
			return fmt.Errorf("listing decision table versions: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var dtVersionGetCmd = &cobra.Command{
	Use:   "version <code> <version>",
	Short: "Get a specific decision table version",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/decision-tables/"+args[0]+"/versions/"+args[1], nil)
		if err != nil {
			return fmt.Errorf("getting decision table version: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

func init() {
	addStandardListFlags(dtListCmd)

	dtCreateCmd.Flags().String("code", "", "Table code")
	dtCreateCmd.Flags().String("name", "", "Table name")
	dtCreateCmd.Flags().String("description", "", "Table description")

	dtUpdateCmd.Flags().String("name", "", "Table name")
	dtUpdateCmd.Flags().String("description", "", "Table description")
	dtUpdateCmd.Flags().String("status", "", "Table status")

	decisionTableCmd.AddCommand(dtListCmd)
	decisionTableCmd.AddCommand(dtGetCmd)
	decisionTableCmd.AddCommand(dtCreateCmd)
	decisionTableCmd.AddCommand(dtUpdateCmd)
	decisionTableCmd.AddCommand(dtVersionsCmd)
	decisionTableCmd.AddCommand(dtVersionGetCmd)
	rootCmd.AddCommand(decisionTableCmd)
}
