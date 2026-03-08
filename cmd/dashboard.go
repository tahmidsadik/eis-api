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

var dashboardCmd = &cobra.Command{
	Use:     "dashboard",
	Short:   "Manage dashboards",
	Aliases: []string{"dash"},
}

var dashboardListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List dashboards",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/tenantservice/v1/dashboards", query)
		}

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/dashboards", query)
		if err != nil {
			return fmt.Errorf("listing dashboards: %w", err)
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

var dashboardGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get dashboard details",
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

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/dashboards/"+args[0], query)
		if err != nil {
			return fmt.Errorf("getting dashboard: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Dashboard Details")
		output.PrintMessage("─────────────────")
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

var dashboardDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a dashboard",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/tenantservice/v1/dashboards/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting dashboard: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "code": args[0]})
		}

		output.PrintMessage("Dashboard %s deleted.", args[0])
		return nil
	},
}

func init() {
	addStandardListFlags(dashboardListCmd)
	dashboardGetCmd.Flags().String("expand", "", "Expand nested fields")

	dashboardCmd.AddCommand(dashboardListCmd)
	dashboardCmd.AddCommand(dashboardGetCmd)
	dashboardCmd.AddCommand(dashboardDeleteCmd)
	rootCmd.AddCommand(dashboardCmd)
}
