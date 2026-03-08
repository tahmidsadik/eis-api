package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

const insuranceServiceName = "insuranceservice"

var policyCmd = &cobra.Command{
	Use:     "policy",
	Short:   "Manage policies",
	Aliases: []string{"pol"},
}

var policyListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List policies",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/insuranceservice/v1/policies", query)
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/policies", query)
		if err != nil {
			return fmt.Errorf("listing policies: %w", err)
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
			{Header: "POLICY #"},
			{Header: "PRODUCT"},
			{Header: "STATUS"},
			{Header: "START DATE"},
			{Header: "CREATED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["code"]),
				str(item["policyNumber"]),
				str(item["productCode"]),
				str(item["status"]),
				str(item["startDate"]),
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

var policyGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get policy details",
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

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/policies/"+args[0], query)
		if err != nil {
			return fmt.Errorf("getting policy: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Policy Details")
		output.PrintMessage("──────────────")
		for _, field := range []struct{ label, key string }{
			{"Code", "code"},
			{"Policy #", "policyNumber"},
			{"Product", "productCode"},
			{"Status", "status"},
			{"Start Date", "startDate"},
			{"End Date", "endDate"},
			{"Premium", "premium"},
			{"Account", "accountCode"},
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

var policyCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a policy",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"product-code": "productCode",
			"account-code": "accountCode",
			"start-date":   "startDate",
			"end-date":     "endDate",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/policies", body)
		if err != nil {
			return fmt.Errorf("creating policy: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Policy created: %s", str(result["code"]))
		return nil
	},
}

var policyUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a policy",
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
			"end-date":     "endDate",
			"status":       "status",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/policies/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating policy: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Policy %s updated.", args[0])
		return nil
	},
}

var policyCurrentVersionCmd = &cobra.Command{
	Use:   "current-version <code>",
	Short: "Get current policy version",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/policies/"+args[0]+"/current-version", nil)
		if err != nil {
			return fmt.Errorf("getting current version: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var policyVersionsCmd = &cobra.Command{
	Use:   "versions <policy-code>",
	Short: "List policy versions",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/policies/"+args[0]+"/versions", nil)
		if err != nil {
			return fmt.Errorf("listing policy versions: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var policyObjectsCmd = &cobra.Command{
	Use:   "objects",
	Short: "List policy objects",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/policies/policy-objects", query)
		if err != nil {
			return fmt.Errorf("listing policy objects: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var policyActivateCmd = &cobra.Command{
	Use:   "activate <policy-code>",
	Short: "Activate a suspended policy",
	Args:  cobra.ExactArgs(1),
	RunE:  policyActionRunner("activate", "activating"),
}

var policySuspendCmd = &cobra.Command{
	Use:   "suspend <policy-code>",
	Short: "Suspend a policy",
	Args:  cobra.ExactArgs(1),
	RunE:  policyActionRunner("suspend", "suspending"),
}

var policyTerminateCmd = &cobra.Command{
	Use:   "terminate <policy-code>",
	Short: "Terminate a policy",
	Args:  cobra.ExactArgs(1),
	RunE:  policyActionRunner("terminate", "terminating"),
}

var policyWithdrawCmd = &cobra.Command{
	Use:   "withdraw <policy-code>",
	Short: "Withdraw a policy",
	Args:  cobra.ExactArgs(1),
	RunE:  policyActionRunner("withdraw", "withdrawing"),
}

func policyActionRunner(action, gerund string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/policies/"+args[0]+"/"+action, nil)
		if err != nil {
			return fmt.Errorf("%s policy: %w", gerund, err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Policy %s: %s.", args[0], action)
		return nil
	}
}

// Draft subcommands
var policyDraftCmd = &cobra.Command{
	Use:   "draft",
	Short: "Manage policy drafts",
}

var policyDraftGetCmd = &cobra.Command{
	Use:   "get <policy-code>",
	Short: "Get draft for a policy",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/policies/"+args[0]+"/draft", nil)
		if err != nil {
			return fmt.Errorf("getting draft: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var policyDraftCreateCmd = &cobra.Command{
	Use:   "create <policy-code>",
	Short: "Create a draft for a policy",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/policies/"+args[0]+"/draft", nil)
		if err != nil {
			return fmt.Errorf("creating draft: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Draft created for policy %s.", args[0])
		return nil
	},
}

var policyDraftUpdateCmd = &cobra.Command{
	Use:   "update <policy-code>",
	Short: "Update a policy draft",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Patch(context.Background(), "/insuranceservice/v1/policies/"+args[0]+"/draft", nil)
		if err != nil {
			return fmt.Errorf("updating draft: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Draft updated for policy %s.", args[0])
		return nil
	},
}

var policyDraftDeleteCmd = &cobra.Command{
	Use:   "delete <policy-code>",
	Short: "Delete a policy draft",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/insuranceservice/v1/policies/"+args[0]+"/draft")
		if err != nil {
			return fmt.Errorf("deleting draft: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "policyCode": args[0]})
		}

		output.PrintMessage("Draft deleted for policy %s.", args[0])
		return nil
	},
}

// addStandardListFlags registers common query flags for list commands
func addStandardListFlags(cmd *cobra.Command) {
	cmd.Flags().Int("page-size", 25, "Number of results per page")
	cmd.Flags().String("filters", "", "Filter expression (e.g. status==ACTIVE;createdAt>=2024-01-01)")
	cmd.Flags().String("search", "", "Search query")
	cmd.Flags().String("expand", "", "Expand nested fields")
	cmd.Flags().String("order", "", "Sort order")
	cmd.Flags().String("property", "", "Select specific fields to return")
	cmd.Flags().Bool("page-all", false, "Fetch all pages and stream as NDJSON (one JSON object per line)")
}

// standardListQuery reads common list flags and returns url.Values
func standardListQuery(cmd *cobra.Command) url.Values {
	query := url.Values{}
	if v, _ := cmd.Flags().GetInt("page-size"); v > 0 {
		query.Set("pageSize", strconv.Itoa(v))
	}
	for _, p := range []struct{ flag, param string }{
		{"filters", "filters"},
		{"search", "search"},
		{"expand", "expand"},
		{"order", "order"},
		{"property", "property"},
	} {
		if v, _ := cmd.Flags().GetString(p.flag); v != "" {
			query.Set(p.param, v)
		}
	}
	return query
}

// buildFlagMap reads all named flags and returns a map for JSON body
func buildFlagMap(cmd *cobra.Command, flagToKey map[string]string) map[string]any {
	body := map[string]any{}
	for flag, key := range flagToKey {
		if v, _ := cmd.Flags().GetString(flag); v != "" {
			body[key] = v
		}
	}
	return body
}

// buildChangedFlagMap reads only explicitly changed flags
func buildChangedFlagMap(cmd *cobra.Command, flagToKey map[string]string) map[string]any {
	body := map[string]any{}
	for flag, key := range flagToKey {
		if cmd.Flags().Changed(flag) {
			v, _ := cmd.Flags().GetString(flag)
			body[key] = v
		}
	}
	return body
}

// parseJSONInput parses --json flag value. Supports "-" for stdin.
func parseJSONInput(raw string) (map[string]any, error) {
	if raw == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, fmt.Errorf("reading stdin: %w", err)
		}
		raw = string(data)
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, fmt.Errorf("parsing JSON input: %w", err)
	}
	return result, nil
}

// buildBodyWithJSON builds request body from --json flag, with individual flags merged on top.
// If --json is set, uses it as base; non-empty flag values override. If --json is not set, falls back to buildFlagMap.
func buildBodyWithJSON(cmd *cobra.Command, flagToKey map[string]string) (map[string]any, error) {
	if jsonInput != "" {
		body, err := parseJSONInput(jsonInput)
		if err != nil {
			return nil, err
		}
		for flag, key := range flagToKey {
			if v, _ := cmd.Flags().GetString(flag); v != "" {
				body[key] = v
			}
		}
		return body, nil
	}
	return buildFlagMap(cmd, flagToKey), nil
}

// buildBodyWithJSONChanged is the update variant - only merges explicitly changed flags.
func buildBodyWithJSONChanged(cmd *cobra.Command, flagToKey map[string]string) (map[string]any, error) {
	if jsonInput != "" {
		body, err := parseJSONInput(jsonInput)
		if err != nil {
			return nil, err
		}
		for flag, key := range flagToKey {
			if cmd.Flags().Changed(flag) {
				v, _ := cmd.Flags().GetString(flag)
				body[key] = v
			}
		}
		return body, nil
	}
	return buildChangedFlagMap(cmd, flagToKey), nil
}

// streamAllPages fetches all pages and writes each item as an NDJSON line to stdout.
func streamAllPages(apiClient *client.APIClient, path string, query url.Values) error {
	query.Set("pageSize", "100")
	enc := json.NewEncoder(os.Stdout)

	for {
		resp, err := apiClient.Get(context.Background(), path, query)
		if err != nil {
			return fmt.Errorf("fetching page: %w", err)
		}

		var result client.PaginatedResponse[map[string]any]
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			resp.Body.Close()
			return fmt.Errorf("parsing response: %w", err)
		}
		resp.Body.Close()

		for _, item := range result.Items {
			if err := enc.Encode(item); err != nil {
				return fmt.Errorf("writing output: %w", err)
			}
		}

		if result.NextPageToken == "" {
			break
		}
		query.Set("pageToken", result.NextPageToken)
	}
	return nil
}

func init() {
	addStandardListFlags(policyListCmd)

	policyGetCmd.Flags().String("expand", "", "Expand nested fields")

	policyCreateCmd.Flags().String("product-code", "", "Product code")
	policyCreateCmd.Flags().String("account-code", "", "Account code")
	policyCreateCmd.Flags().String("start-date", "", "Policy start date")
	policyCreateCmd.Flags().String("end-date", "", "Policy end date")

	policyUpdateCmd.Flags().String("product-code", "", "Product code")
	policyUpdateCmd.Flags().String("account-code", "", "Account code")
	policyUpdateCmd.Flags().String("start-date", "", "Policy start date")
	policyUpdateCmd.Flags().String("end-date", "", "Policy end date")
	policyUpdateCmd.Flags().String("status", "", "Policy status")

	addStandardListFlags(policyObjectsCmd)

	policyDraftCmd.AddCommand(policyDraftGetCmd)
	policyDraftCmd.AddCommand(policyDraftCreateCmd)
	policyDraftCmd.AddCommand(policyDraftUpdateCmd)
	policyDraftCmd.AddCommand(policyDraftDeleteCmd)

	policyCmd.AddCommand(policyListCmd)
	policyCmd.AddCommand(policyGetCmd)
	policyCmd.AddCommand(policyCreateCmd)
	policyCmd.AddCommand(policyUpdateCmd)
	policyCmd.AddCommand(policyCurrentVersionCmd)
	policyCmd.AddCommand(policyVersionsCmd)
	policyCmd.AddCommand(policyObjectsCmd)
	policyCmd.AddCommand(policyActivateCmd)
	policyCmd.AddCommand(policySuspendCmd)
	policyCmd.AddCommand(policyTerminateCmd)
	policyCmd.AddCommand(policyWithdrawCmd)
	policyCmd.AddCommand(policyDraftCmd)
	rootCmd.AddCommand(policyCmd)
}
