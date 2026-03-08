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

var customSchemaCmd = &cobra.Command{
	Use:     "custom-schema",
	Short:   "Manage custom schemas",
	Aliases: []string{"cs"},
}

var csListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List custom schemas",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/tenantservice/v1/custom-schemas", query)
		}

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/custom-schemas", query)
		if err != nil {
			return fmt.Errorf("listing custom schemas: %w", err)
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
			{Header: "ENTITY"},
			{Header: "CREATED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["code"]),
				str(item["name"]),
				str(item["entity"]),
				str(item["createdAt"]),
			})
		}

		output.PrintTable(columns, rows)
		return nil
	},
}

var csGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get custom schema details",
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

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/custom-schemas/"+args[0], query)
		if err != nil {
			return fmt.Errorf("getting custom schema: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Custom Schema Details")
		output.PrintMessage("─────────────────────")
		for _, field := range []struct{ label, key string }{
			{"Code", "code"},
			{"Name", "name"},
			{"Entity", "entity"},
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

func init() {
	addStandardListFlags(csListCmd)
	csGetCmd.Flags().String("expand", "", "Expand nested fields")

	customSchemaCmd.AddCommand(csListCmd)
	customSchemaCmd.AddCommand(csGetCmd)
	rootCmd.AddCommand(customSchemaCmd)
}
