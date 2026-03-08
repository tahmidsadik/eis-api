package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

const processManagerServiceName = "processmanager"

// --- Workflows ---

var workflowCmd = &cobra.Command{
	Use:     "workflow",
	Short:   "Manage workflows",
	Aliases: []string{"wf"},
}

var wfListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List workflows",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/processmanager/v1/workflows", query)
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/workflows", query)
		if err != nil {
			return fmt.Errorf("listing workflows: %w", err)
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

var wfGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get workflow details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/workflows/"+args[0], nil)
		if err != nil {
			return fmt.Errorf("getting workflow: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Workflow Details")
		output.PrintMessage("────────────────")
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

var wfCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a workflow",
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

		resp, err := apiClient.Post(context.Background(), "/processmanager/v1/workflows", body)
		if err != nil {
			return fmt.Errorf("creating workflow: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Workflow created: %s", str(result["code"]))
		return nil
	},
}

var wfTriggerCmd = &cobra.Command{
	Use:   "trigger <code>",
	Short: "Trigger a workflow (async)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/processmanager/v1/workflows/"+args[0]+"/trigger", nil)
		if err != nil {
			return fmt.Errorf("triggering workflow: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Workflow %s triggered.", args[0])
		return nil
	},
}

var wfTriggerSyncCmd = &cobra.Command{
	Use:   "trigger-sync <code>",
	Short: "Trigger a workflow (synchronous)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/processmanager/v1/workflows/"+args[0]+"/trigger-sync", nil)
		if err != nil {
			return fmt.Errorf("triggering workflow sync: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

// --- Workflow Versions ---

var wfVersionCmd = &cobra.Command{
	Use:     "workflow-version",
	Short:   "Manage workflow versions",
	Aliases: []string{"wfv"},
}

var wfvListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List workflow versions",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/processmanager/v1/workflow/versions", query)
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/workflow/versions", query)
		if err != nil {
			return fmt.Errorf("listing workflow versions: %w", err)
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
			{Header: "WORKFLOW"},
			{Header: "VERSION"},
			{Header: "STATUS"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["code"]),
				str(item["workflowCode"]),
				str(item["version"]),
				str(item["status"]),
			})
		}

		output.PrintTable(columns, rows)
		return nil
	},
}

var wfvGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get workflow version",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/workflow/versions/"+args[0], nil)
		if err != nil {
			return fmt.Errorf("getting workflow version: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

// --- Workflow Instances ---

var wfInstanceCmd = &cobra.Command{
	Use:     "workflow-instance",
	Short:   "Manage workflow instances",
	Aliases: []string{"wfi"},
}

var wfiListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List workflow instances",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/processmanager/v1/workflow-instances", query)
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/workflow-instances", query)
		if err != nil {
			return fmt.Errorf("listing workflow instances: %w", err)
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
			{Header: "WORKFLOW"},
			{Header: "STATUS"},
			{Header: "STARTED"},
			{Header: "COMPLETED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["code"]),
				str(item["workflowCode"]),
				str(item["status"]),
				str(item["startedAt"]),
				str(item["completedAt"]),
			})
		}

		output.PrintTable(columns, rows)
		if result.NextPageToken != "" {
			output.PrintMessage("\nMore results available. Use --page-size to fetch more.")
		}
		return nil
	},
}

var wfiGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get workflow instance",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/workflow-instances/"+args[0], nil)
		if err != nil {
			return fmt.Errorf("getting workflow instance: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Workflow Instance")
		output.PrintMessage("─────────────────")
		for _, field := range []struct{ label, key string }{
			{"Code", "code"},
			{"Workflow", "workflowCode"},
			{"Status", "status"},
			{"Started", "startedAt"},
			{"Completed", "completedAt"},
			{"Error", "error"},
		} {
			if v, ok := result[field.key]; ok && v != nil {
				output.PrintMessage("  %-14s %v", field.label+":", v)
			}
		}
		return nil
	},
}

var wfiCancelCmd = &cobra.Command{
	Use:   "cancel <code>",
	Short: "Cancel a workflow instance",
	Args:  cobra.ExactArgs(1),
	RunE:  wfiActionRunner("cancel", "cancelling"),
}

var wfiRetryCmd = &cobra.Command{
	Use:   "retry <code>",
	Short: "Retry a workflow instance",
	Args:  cobra.ExactArgs(1),
	RunE:  wfiActionRunner("retry", "retrying"),
}

func wfiActionRunner(action, gerund string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/processmanager/v1/workflow-instances/"+args[0]+"/"+action, nil)
		if err != nil {
			return fmt.Errorf("%s workflow instance: %w", gerund, err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Workflow instance %s: %s.", args[0], action)
		return nil
	}
}

var wfiArchiveVarsCmd = &cobra.Command{
	Use:   "archive-variables <code>",
	Short: "Archive workflow instance variables",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/processmanager/v1/workflow-instances/"+args[0]+"/archive-variables", nil)
		if err != nil {
			return fmt.Errorf("archiving variables: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Variables archived for instance %s.", args[0])
		return nil
	},
}

var wfiGetVarsCmd = &cobra.Command{
	Use:   "variables <code> <task-key>",
	Short: "Get workflow instance variables for a task",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/processmanager/v1/workflow-instances/"+args[0]+"/variables/"+args[1], nil)
		if err != nil {
			return fmt.Errorf("getting instance variables: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

// --- Service Event ---

var serviceEventCmd = &cobra.Command{
	Use:     "service-event",
	Short:   "Manage service events",
	Aliases: []string{"se"},
}

var seDefineCmd = &cobra.Command{
	Use:   "define",
	Short: "Define a service event",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(processManagerServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"name":    "name",
			"service": "service",
			"event":   "event",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/processmanager/v1/service-event/define", body)
		if err != nil {
			return fmt.Errorf("defining service event: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Service event defined.")
		return nil
	},
}

func init() {
	// Workflows
	addStandardListFlags(wfListCmd)

	wfCreateCmd.Flags().String("code", "", "Workflow code")
	wfCreateCmd.Flags().String("name", "", "Workflow name")
	wfCreateCmd.Flags().String("description", "", "Workflow description")

	workflowCmd.AddCommand(wfListCmd)
	workflowCmd.AddCommand(wfGetCmd)
	workflowCmd.AddCommand(wfCreateCmd)
	workflowCmd.AddCommand(wfTriggerCmd)
	workflowCmd.AddCommand(wfTriggerSyncCmd)
	rootCmd.AddCommand(workflowCmd)

	// Workflow versions
	addStandardListFlags(wfvListCmd)

	wfVersionCmd.AddCommand(wfvListCmd)
	wfVersionCmd.AddCommand(wfvGetCmd)
	rootCmd.AddCommand(wfVersionCmd)

	// Workflow instances
	addStandardListFlags(wfiListCmd)

	wfInstanceCmd.AddCommand(wfiListCmd)
	wfInstanceCmd.AddCommand(wfiGetCmd)
	wfInstanceCmd.AddCommand(wfiCancelCmd)
	wfInstanceCmd.AddCommand(wfiRetryCmd)
	wfInstanceCmd.AddCommand(wfiArchiveVarsCmd)
	wfInstanceCmd.AddCommand(wfiGetVarsCmd)
	rootCmd.AddCommand(wfInstanceCmd)

	// Service event
	seDefineCmd.Flags().String("name", "", "Event name")
	seDefineCmd.Flags().String("service", "", "Service name")
	seDefineCmd.Flags().String("event", "", "Event type")

	serviceEventCmd.AddCommand(seDefineCmd)
	rootCmd.AddCommand(serviceEventCmd)
}
