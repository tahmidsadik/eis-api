package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

const billingServiceName = "billingservice"

// --- Invoices ---

var invoiceCmd = &cobra.Command{
	Use:     "invoice",
	Short:   "Manage invoices",
	Aliases: []string{"inv"},
}

var invoiceListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List invoices",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/billingservice/v1/invoices", query)
		}

		resp, err := apiClient.Get(context.Background(), "/billingservice/v1/invoices", query)
		if err != nil {
			return fmt.Errorf("listing invoices: %w", err)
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
			{Header: "INVOICE #"},
			{Header: "POLICY"},
			{Header: "TYPE"},
			{Header: "STATUS"},
			{Header: "AMOUNT"},
			{Header: "CREATED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["code"]),
				str(item["invoiceNumber"]),
				str(item["policyCode"]),
				str(item["type"]),
				str(item["status"]),
				str(item["totalAmount"]),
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

var invoiceGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get invoice details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/billingservice/v1/invoices/"+args[0], nil)
		if err != nil {
			return fmt.Errorf("getting invoice: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Invoice Details")
		output.PrintMessage("───────────────")
		for _, field := range []struct{ label, key string }{
			{"Code", "code"},
			{"Invoice #", "invoiceNumber"},
			{"Policy", "policyCode"},
			{"Type", "type"},
			{"Status", "status"},
			{"Amount", "totalAmount"},
			{"Currency", "currency"},
			{"Due Date", "dueDate"},
			{"Period From", "periodFrom"},
			{"Period To", "periodTo"},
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

var invoiceCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an invoice",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"policy-code": "policyCode",
			"type":        "type",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/billingservice/v1/invoices", body)
		if err != nil {
			return fmt.Errorf("creating invoice: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Invoice created: %s", str(result["code"]))
		return nil
	},
}

var invoiceBillingDatesCmd = &cobra.Command{
	Use:   "billing-dates",
	Short: "List policies billing dates",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		resp, err := apiClient.Get(context.Background(), "/billingservice/v1/invoices/policies-billing-dates", query)
		if err != nil {
			return fmt.Errorf("listing billing dates: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

// --- Specialized invoice types ---

var invoiceRecurringCmd = &cobra.Command{
	Use:   "create-recurring",
	Short: "Create a recurring invoice",
	RunE:  billingPostRunner("/billingservice/v1/recurring-invoices", "recurring invoice"),
}

var invoiceInitialCmd = &cobra.Command{
	Use:   "create-initial",
	Short: "Create an initial invoice",
	RunE:  billingPostRunner("/billingservice/v1/initial-invoices", "initial invoice"),
}

var invoiceCorrectionCmd = &cobra.Command{
	Use:   "create-correction",
	Short: "Create a correction invoice",
	RunE:  billingPostRunner("/billingservice/v1/correction-invoices", "correction invoice"),
}

var invoiceEstimatedCmd = &cobra.Command{
	Use:   "create-estimated",
	Short: "Create an estimated invoice",
	RunE:  billingPostRunner("/billingservice/v1/estimated-invoices", "estimated invoice"),
}

var invoiceEstimatedIntervalCmd = &cobra.Command{
	Use:   "create-estimated-interval",
	Short: "Create an estimated invoice by interval",
	RunE:  billingPostRunner("/billingservice/v1/estimated-invoices/interval", "estimated interval invoice"),
}

var invoiceEstimatedCustomCmd = &cobra.Command{
	Use:   "create-estimated-custom",
	Short: "Create a custom estimated invoice",
	RunE:  billingPostRunner("/billingservice/v1/estimated-invoices/custom", "custom estimated invoice"),
}

func billingPostRunner(path, resourceName string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"policy-code": "policyCode",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), path, body)
		if err != nil {
			return fmt.Errorf("creating %s: %w", resourceName, err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("%s created: %s", resourceName, str(result["code"]))
		return nil
	}
}

// --- Draft Invoices ---

var draftInvoiceCmd = &cobra.Command{
	Use:     "draft-invoice",
	Short:   "Manage draft invoices",
	Aliases: []string{"di"},
}

var diCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a draft invoice",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"policy-code": "policyCode",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/billingservice/v1/draft-invoices", body)
		if err != nil {
			return fmt.Errorf("creating draft invoice: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Draft invoice created: %s", str(result["code"]))
		return nil
	},
}

var diDeleteAllCmd = &cobra.Command{
	Use:   "delete-all",
	Short: "Delete all draft invoices",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/billingservice/v1/draft-invoices")
		if err != nil {
			return fmt.Errorf("deleting draft invoices: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted"})
		}

		output.PrintMessage("All draft invoices deleted.")
		return nil
	},
}

var diDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a draft invoice",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/billingservice/v1/draft-invoices/code")
		if err != nil {
			return fmt.Errorf("deleting draft invoice: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "code": args[0]})
		}

		output.PrintMessage("Draft invoice %s deleted.", args[0])
		return nil
	},
}

// --- Policy Billing ---

var policyBillingCmd = &cobra.Command{
	Use:     "policy-billing",
	Short:   "Manage policy billings",
	Aliases: []string{"pb"},
}

var pbListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List policy billings",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/billingservice/v1/policies-billings", query)
		}

		resp, err := apiClient.Get(context.Background(), "/billingservice/v1/policies-billings", query)
		if err != nil {
			return fmt.Errorf("listing policy billings: %w", err)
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
			{Header: "POLICY"},
			{Header: "STATUS"},
			{Header: "FREQUENCY"},
			{Header: "CREATED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["code"]),
				str(item["policyCode"]),
				str(item["status"]),
				str(item["billingFrequency"]),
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

var pbCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a policy billing",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"policy-code":       "policyCode",
			"billing-frequency": "billingFrequency",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/billingservice/v1/policies-billings", body)
		if err != nil {
			return fmt.Errorf("creating policy billing: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Policy billing created: %s", str(result["code"]))
		return nil
	},
}

var pbUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a policy billing",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(billingServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"billing-frequency": "billingFrequency",
			"status":            "status",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), "/billingservice/v1/policies-billings/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating policy billing: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Policy billing %s updated.", args[0])
		return nil
	},
}

func init() {
	// Invoices
	addStandardListFlags(invoiceListCmd)

	invoiceCreateCmd.Flags().String("policy-code", "", "Policy code")
	invoiceCreateCmd.Flags().String("type", "", "Invoice type")

	addStandardListFlags(invoiceBillingDatesCmd)

	// Specialized invoice types share --policy-code flag
	for _, cmd := range []*cobra.Command{
		invoiceRecurringCmd, invoiceInitialCmd, invoiceCorrectionCmd,
		invoiceEstimatedCmd, invoiceEstimatedIntervalCmd, invoiceEstimatedCustomCmd,
	} {
		cmd.Flags().String("policy-code", "", "Policy code")
	}

	invoiceCmd.AddCommand(invoiceListCmd)
	invoiceCmd.AddCommand(invoiceGetCmd)
	invoiceCmd.AddCommand(invoiceCreateCmd)
	invoiceCmd.AddCommand(invoiceBillingDatesCmd)
	invoiceCmd.AddCommand(invoiceRecurringCmd)
	invoiceCmd.AddCommand(invoiceInitialCmd)
	invoiceCmd.AddCommand(invoiceCorrectionCmd)
	invoiceCmd.AddCommand(invoiceEstimatedCmd)
	invoiceCmd.AddCommand(invoiceEstimatedIntervalCmd)
	invoiceCmd.AddCommand(invoiceEstimatedCustomCmd)
	rootCmd.AddCommand(invoiceCmd)

	// Draft invoices
	diCreateCmd.Flags().String("policy-code", "", "Policy code")

	draftInvoiceCmd.AddCommand(diCreateCmd)
	draftInvoiceCmd.AddCommand(diDeleteCmd)
	draftInvoiceCmd.AddCommand(diDeleteAllCmd)
	rootCmd.AddCommand(draftInvoiceCmd)

	// Policy billings
	addStandardListFlags(pbListCmd)

	pbCreateCmd.Flags().String("policy-code", "", "Policy code")
	pbCreateCmd.Flags().String("billing-frequency", "", "Billing frequency")

	pbUpdateCmd.Flags().String("billing-frequency", "", "Billing frequency")
	pbUpdateCmd.Flags().String("status", "", "Billing status")

	policyBillingCmd.AddCommand(pbListCmd)
	policyBillingCmd.AddCommand(pbCreateCmd)
	policyBillingCmd.AddCommand(pbUpdateCmd)
	rootCmd.AddCommand(policyBillingCmd)
}
