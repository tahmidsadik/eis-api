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

var dataReportCmd = &cobra.Command{
	Use:     "data-report",
	Short:   "Manage data reports",
	Aliases: []string{"dr"},
}

var drListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List data reports",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/tenantservice/v1/data-reports", query)
		}

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/data-reports", query)
		if err != nil {
			return fmt.Errorf("listing data reports: %w", err)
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
		return nil
	},
}

var drGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get data report details",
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

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/data-reports/"+args[0], query)
		if err != nil {
			return fmt.Errorf("getting data report: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Data Report Details")
		output.PrintMessage("───────────────────")
		for _, field := range []struct{ label, key string }{
			{"Code", "code"},
			{"Name", "name"},
			{"Status", "status"},
			{"Created", "createdAt"},
			{"Updated", "updatedAt"},
		} {
			if v, ok := result[field.key]; ok && v != nil {
				output.PrintMessage("  %-12s %v", field.label+":", v)
			}
		}
		return nil
	},
}

var drDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a data report",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/tenantservice/v1/data-reports/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting data report: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "id": args[0]})
		}

		output.PrintMessage("Data report %s deleted.", args[0])
		return nil
	},
}

var drRunCmd = &cobra.Command{
	Use:   "run <report-code>",
	Short: "Execute a data report",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		body := map[string]string{"reportCode": args[0]}
		resp, err := apiClient.Post(context.Background(), "/tenantservice/v1/data-report-executor", body)
		if err != nil {
			return fmt.Errorf("executing data report: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		// Always output JSON for run results since they're dynamic data
		return output.PrintJSON(result)
	},
}

func init() {
	addStandardListFlags(drListCmd)
	drGetCmd.Flags().String("expand", "", "Expand nested fields")

	dataReportCmd.AddCommand(drListCmd)
	dataReportCmd.AddCommand(drGetCmd)
	dataReportCmd.AddCommand(drDeleteCmd)
	dataReportCmd.AddCommand(drRunCmd)
	rootCmd.AddCommand(dataReportCmd)
}
