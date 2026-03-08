package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var roleCmd = &cobra.Command{
	Use:   "role",
	Short: "Manage roles",
}

var roleListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List roles",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/tenantservice/v1/roles", query)
		}

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/roles", query)
		if err != nil {
			return fmt.Errorf("listing roles: %w", err)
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
			{Header: "CODE"},
			{Header: "NAME"},
			{Header: "DESCRIPTION"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["id"]),
				str(item["code"]),
				str(item["name"]),
				str(item["description"]),
			})
		}

		output.PrintTable(columns, rows)
		return nil
	},
}

func init() {
	addStandardListFlags(roleListCmd)

	roleCmd.AddCommand(roleListCmd)
	rootCmd.AddCommand(roleCmd)
}
