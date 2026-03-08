package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var leadCmd = &cobra.Command{
	Use:   "lead",
	Short: "Manage leads",
}

var leadListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List leads",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/insuranceservice/v1/leads", query)
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/leads", query)
		if err != nil {
			return fmt.Errorf("listing leads: %w", err)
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
			{Header: "PRODUCT"},
			{Header: "STATUS"},
			{Header: "ACCOUNT"},
			{Header: "CREATED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["code"]),
				str(item["productCode"]),
				str(item["status"]),
				str(item["accountCode"]),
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

var leadGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get lead details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		expand, _ := cmd.Flags().GetString("expand")
		query := url.Values{}
		if expand != "" {
			query.Set("expand", expand)
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/leads/"+args[0], query)
		if err != nil {
			return fmt.Errorf("getting lead: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Lead Details")
		output.PrintMessage("────────────")
		for _, field := range []struct{ label, key string }{
			{"Code", "code"},
			{"Product", "productCode"},
			{"Status", "status"},
			{"Account", "accountCode"},
			{"Premium", "premium"},
			{"Start Date", "startDate"},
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

var leadCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a lead",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"product-code": "productCode",
			"account-code": "accountCode",
			"start-date":   "startDate",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/leads", body)
		if err != nil {
			return fmt.Errorf("creating lead: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Lead created: %s", str(result["code"]))
		return nil
	},
}

var leadUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a lead",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"product-code": "productCode",
			"account-code": "accountCode",
			"start-date":   "startDate",
			"status":       "status",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/leads/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating lead: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Lead %s updated.", args[0])
		return nil
	},
}

var leadDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a lead",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/insuranceservice/v1/leads/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting lead: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "code": args[0]})
		}

		output.PrintMessage("Lead %s deleted.", args[0])
		return nil
	},
}

var leadCloneCmd = &cobra.Command{
	Use:   "clone <code>",
	Short: "Clone a lead",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/leads/"+args[0]+"/clone", nil)
		if err != nil {
			return fmt.Errorf("cloning lead: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Lead cloned: %s", str(result["code"]))
		return nil
	},
}

var leadVersionsCmd = &cobra.Command{
	Use:   "versions <code>",
	Short: "List lead versions",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/leads/"+args[0]+"/versions", nil)
		if err != nil {
			return fmt.Errorf("listing lead versions: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var leadVersionGetCmd = &cobra.Command{
	Use:   "version <code> <version>",
	Short: "Get a specific lead version",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/leads/"+args[0]+"/versions/"+args[1], nil)
		if err != nil {
			return fmt.Errorf("getting lead version: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

// Lead status commands
var leadStatusCmd = &cobra.Command{
	Use:   "lead-status",
	Short: "Manage lead statuses",
	Aliases: []string{"ls-status"},
}

var leadStatusListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List lead statuses",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		pageSize, _ := cmd.Flags().GetInt("page-size")
		query := url.Values{}
		if pageSize > 0 {
			query.Set("pageSize", strconv.Itoa(pageSize))
		}

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/insuranceservice/v1/lead-statuses", query)
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/lead-statuses", query)
		if err != nil {
			return fmt.Errorf("listing lead statuses: %w", err)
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
			{Header: "DESCRIPTION"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["code"]),
				str(item["name"]),
				str(item["description"]),
			})
		}

		output.PrintTable(columns, rows)
		return nil
	},
}

var leadStatusGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get lead status details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/lead-statuses/"+args[0], nil)
		if err != nil {
			return fmt.Errorf("getting lead status: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var leadStatusCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a lead status",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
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

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/lead-statuses", body)
		if err != nil {
			return fmt.Errorf("creating lead status: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Lead status created: %s", str(result["code"]))
		return nil
	},
}

var leadStatusUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a lead status",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"name":        "name",
			"description": "description",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/lead-statuses/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating lead status: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Lead status %s updated.", args[0])
		return nil
	},
}

var leadStatusDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a lead status",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/insuranceservice/v1/lead-statuses/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting lead status: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "code": args[0]})
		}

		output.PrintMessage("Lead status %s deleted.", args[0])
		return nil
	},
}

func init() {
	addStandardListFlags(leadListCmd)

	leadGetCmd.Flags().String("expand", "", "Expand nested fields")

	leadCreateCmd.Flags().String("product-code", "", "Product code")
	leadCreateCmd.Flags().String("account-code", "", "Account code")
	leadCreateCmd.Flags().String("start-date", "", "Lead start date")

	leadUpdateCmd.Flags().String("product-code", "", "Product code")
	leadUpdateCmd.Flags().String("account-code", "", "Account code")
	leadUpdateCmd.Flags().String("start-date", "", "Lead start date")
	leadUpdateCmd.Flags().String("status", "", "Lead status")

	addStandardListFlags(leadStatusListCmd)

	leadStatusCreateCmd.Flags().String("code", "", "Status code")
	leadStatusCreateCmd.Flags().String("name", "", "Status name")
	leadStatusCreateCmd.Flags().String("description", "", "Status description")

	leadStatusUpdateCmd.Flags().String("name", "", "Status name")
	leadStatusUpdateCmd.Flags().String("description", "", "Status description")

	leadCmd.AddCommand(leadListCmd)
	leadCmd.AddCommand(leadGetCmd)
	leadCmd.AddCommand(leadCreateCmd)
	leadCmd.AddCommand(leadUpdateCmd)
	leadCmd.AddCommand(leadDeleteCmd)
	leadCmd.AddCommand(leadCloneCmd)
	leadCmd.AddCommand(leadVersionsCmd)
	leadCmd.AddCommand(leadVersionGetCmd)
	rootCmd.AddCommand(leadCmd)

	leadStatusCmd.AddCommand(leadStatusListCmd)
	leadStatusCmd.AddCommand(leadStatusGetCmd)
	leadStatusCmd.AddCommand(leadStatusCreateCmd)
	leadStatusCmd.AddCommand(leadStatusUpdateCmd)
	leadStatusCmd.AddCommand(leadStatusDeleteCmd)
	rootCmd.AddCommand(leadStatusCmd)
}
