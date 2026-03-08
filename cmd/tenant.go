package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"eisapi/internal/auth"
	"eisapi/internal/client"
	"eisapi/internal/config"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

const tenantServiceName = "tenantservice"

var tenantCmd = &cobra.Command{
	Use:   "tenant",
	Short: "Manage tenants",
}

var tenantListCmd = &cobra.Command{
	Use:   "list",
	Short: "List tenants",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(tenantServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/tenantservice/v1/tenants", query)
		}

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/tenants", query)
		if err != nil {
			return fmt.Errorf("listing tenants: %w", err)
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
			{Header: "NAME"},
			{Header: "SLUG"},
			{Header: "STATUS"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["id"]),
				str(item["name"]),
				str(item["slug"]),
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

var tenantGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get tenant details",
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

		resp, err := apiClient.Get(context.Background(), "/tenantservice/v1/tenants/"+args[0], query)
		if err != nil {
			return fmt.Errorf("getting tenant: %w", err)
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

		output.PrintMessage("Tenant Details")
		output.PrintMessage("──────────────")
		for _, field := range []struct{ label, key string }{
			{"ID", "id"},
			{"Name", "name"},
			{"Slug", "slug"},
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

// newServiceClient creates an authenticated API client for a service
func newServiceClient(serviceName string) (*client.APIClient, error) {
	ctx, ctxName, err := config.CurrentContext(contextName)
	if err != nil {
		return nil, err
	}

	store := auth.NewTokenStore()
	authClient := auth.NewAuthClient(ctx.ServiceURL("authservice"))
	transport := auth.NewAuthTransport(store, authClient, ctxName)

	baseURL := ctx.ServiceURL(serviceName)
	return client.NewAPIClient(baseURL, transport), nil
}

// str safely converts an interface value to string
func str(v any) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case float64:
		if val == float64(int64(val)) {
			return strconv.FormatInt(int64(val), 10)
		}
		return strconv.FormatFloat(val, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func init() {
	addStandardListFlags(tenantListCmd)

	tenantGetCmd.Flags().String("expand", "", "Expand nested fields")

	tenantCmd.AddCommand(tenantListCmd)
	tenantCmd.AddCommand(tenantGetCmd)
	rootCmd.AddCommand(tenantCmd)
}
