package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

const commissionBasePath = "/insuranceservice/v1/commission-agreements"

var commissionCmd = &cobra.Command{
	Use:     "commission-agreement",
	Short:   "Manage commission agreements",
	Aliases: []string{"ca"},
}

// --- Commission Agreements ---

var caListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List commission agreements",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner(commissionBasePath, []output.Column{
		{Header: "CODE"},
		{Header: "NAME"},
		{Header: "STATUS"},
		{Header: "CREATED"},
	}, []string{"code", "name", "status", "createdAt"}),
}

var caGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get commission agreement",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner(commissionBasePath),
}

var caCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a commission agreement",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"code": "code",
			"name": "name",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), commissionBasePath, body)
		if err != nil {
			return fmt.Errorf("creating commission agreement: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Commission agreement created: %s", str(result["code"]))
		return nil
	},
}

var caUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a commission agreement",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"name":   "name",
			"status": "status",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), commissionBasePath+"/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating commission agreement: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Commission agreement %s updated.", args[0])
		return nil
	},
}

var caDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a commission agreement",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner(commissionBasePath, "commission agreement"),
}

// --- Commission Agreement Versions ---

var caVersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Manage commission agreement versions",
	Aliases: []string{"ver"},
}

var caVersionListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List commission agreement versions",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner(commissionBasePath+"/versions", []output.Column{
		{Header: "CODE"},
		{Header: "NAME"},
		{Header: "STATUS"},
		{Header: "CREATED"},
	}, []string{"code", "name", "status", "createdAt"}),
}

var caVersionGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get commission agreement version",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner(commissionBasePath + "/versions"),
}

var caVersionCreateCmd = &cobra.Command{
	Use:   "create <agreement-code>",
	Short: "Create a version for a commission agreement",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), commissionBasePath+"/"+args[0]+"/versions", nil)
		if err != nil {
			return fmt.Errorf("creating commission agreement version: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Version created for agreement %s.", args[0])
		return nil
	},
}

var caVersionDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a commission agreement version",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner(commissionBasePath+"/versions", "commission agreement version"),
}

// --- Commission Agreement Items ---

var caItemCmd = &cobra.Command{
	Use:   "item",
	Short: "Manage commission agreement items",
}

var caItemListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List commission agreement items",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner(commissionBasePath+"/versions/items", []output.Column{
		{Header: "CODE"},
		{Header: "NAME"},
		{Header: "CREATED"},
	}, []string{"code", "name", "createdAt"}),
}

var caItemGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get commission agreement item",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner(commissionBasePath + "/versions/items"),
}

var caItemCreateCmd = &cobra.Command{
	Use:   "create <version-code>",
	Short: "Create an item for a commission agreement version",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"name": "name",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), commissionBasePath+"/versions/"+args[0]+"/items", body)
		if err != nil {
			return fmt.Errorf("creating commission agreement item: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Item created for version %s.", args[0])
		return nil
	},
}

var caItemUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a commission agreement item",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"name": "name",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), commissionBasePath+"/versions/items/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating commission agreement item: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Commission agreement item %s updated.", args[0])
		return nil
	},
}

var caItemDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a commission agreement item",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner(commissionBasePath+"/versions/items", "commission agreement item"),
}

// --- Commission Agreement Products ---

var caProductCmd = &cobra.Command{
	Use:   "product",
	Short: "Manage commission agreement products",
}

var caProductListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List commission agreement products",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner(commissionBasePath+"/products", []output.Column{
		{Header: "CODE"},
		{Header: "NAME"},
		{Header: "CREATED"},
	}, []string{"code", "name", "createdAt"}),
}

var caProductGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get commission agreement product",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner(commissionBasePath + "/products"),
}

var caProductCreateCmd = &cobra.Command{
	Use:   "create <agreement-code>",
	Short: "Create a product for a commission agreement",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"product-code": "productCode",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), commissionBasePath+"/"+args[0]+"/products", body)
		if err != nil {
			return fmt.Errorf("creating commission agreement product: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Product linked to agreement %s.", args[0])
		return nil
	},
}

var caProductUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a commission agreement product",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"product-code": "productCode",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), commissionBasePath+"/products/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating commission agreement product: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Commission agreement product %s updated.", args[0])
		return nil
	},
}

var caProductDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a commission agreement product",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner(commissionBasePath+"/products", "commission agreement product"),
}

// --- Commission Recipients ---

var caRecipientCmd = &cobra.Command{
	Use:   "recipient",
	Short: "Manage commission recipients",
	Aliases: []string{"rcpt"},
}

var caRecipientListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List commission recipients",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner(commissionBasePath+"/recipients", []output.Column{
		{Header: "CODE"},
		{Header: "NAME"},
		{Header: "CREATED"},
	}, []string{"code", "name", "createdAt"}),
}

var caRecipientGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get commission recipient",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner(commissionBasePath + "/recipients"),
}

var caRecipientCreateCmd = &cobra.Command{
	Use:   "create <agreement-code>",
	Short: "Create a recipient for a commission agreement",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"name": "name",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), commissionBasePath+"/"+args[0]+"/recipients", body)
		if err != nil {
			return fmt.Errorf("creating commission recipient: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Recipient created for agreement %s.", args[0])
		return nil
	},
}

var caRecipientUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a commission recipient",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"name": "name",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), commissionBasePath+"/recipients/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating commission recipient: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Commission recipient %s updated.", args[0])
		return nil
	},
}

var caRecipientDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a commission recipient",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner(commissionBasePath+"/recipients", "commission recipient"),
}

// --- Reusable runners for insurance service patterns ---

func insuranceListRunner(path string, columns []output.Column, keys []string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, path, query)
		}

		resp, err := apiClient.Get(context.Background(), path, query)
		if err != nil {
			return fmt.Errorf("listing resources: %w", err)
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

		var rows [][]string
		for _, item := range result.Items {
			row := make([]string, len(keys))
			for i, key := range keys {
				row[i] = str(item[key])
			}
			rows = append(rows, row)
		}

		output.PrintTable(columns, rows)
		return nil
	}
}

func insuranceGetRunner(basePath string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), basePath+"/"+args[0], nil)
		if err != nil {
			return fmt.Errorf("getting resource: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	}
}

func insuranceDeleteRunner(basePath, resourceName string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), basePath+"/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting %s: %w", resourceName, err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "code": args[0]})
		}

		output.PrintMessage("%s %s deleted.", resourceName, args[0])
		return nil
	}
}

func init() {
	// Commission agreements
	addStandardListFlags(caListCmd)
	caCreateCmd.Flags().String("code", "", "Agreement code")
	caCreateCmd.Flags().String("name", "", "Agreement name")
	caUpdateCmd.Flags().String("name", "", "Agreement name")
	caUpdateCmd.Flags().String("status", "", "Agreement status")

	commissionCmd.AddCommand(caListCmd)
	commissionCmd.AddCommand(caGetCmd)
	commissionCmd.AddCommand(caCreateCmd)
	commissionCmd.AddCommand(caUpdateCmd)
	commissionCmd.AddCommand(caDeleteCmd)

	// Versions
	addStandardListFlags(caVersionListCmd)

	caVersionCmd.AddCommand(caVersionListCmd)
	caVersionCmd.AddCommand(caVersionGetCmd)
	caVersionCmd.AddCommand(caVersionCreateCmd)
	caVersionCmd.AddCommand(caVersionDeleteCmd)
	commissionCmd.AddCommand(caVersionCmd)

	// Items
	addStandardListFlags(caItemListCmd)
	caItemCreateCmd.Flags().String("name", "", "Item name")
	caItemUpdateCmd.Flags().String("name", "", "Item name")

	caItemCmd.AddCommand(caItemListCmd)
	caItemCmd.AddCommand(caItemGetCmd)
	caItemCmd.AddCommand(caItemCreateCmd)
	caItemCmd.AddCommand(caItemUpdateCmd)
	caItemCmd.AddCommand(caItemDeleteCmd)
	commissionCmd.AddCommand(caItemCmd)

	// Products
	addStandardListFlags(caProductListCmd)
	caProductCreateCmd.Flags().String("product-code", "", "Product code")
	caProductUpdateCmd.Flags().String("product-code", "", "Product code")

	caProductCmd.AddCommand(caProductListCmd)
	caProductCmd.AddCommand(caProductGetCmd)
	caProductCmd.AddCommand(caProductCreateCmd)
	caProductCmd.AddCommand(caProductUpdateCmd)
	caProductCmd.AddCommand(caProductDeleteCmd)
	commissionCmd.AddCommand(caProductCmd)

	// Recipients
	addStandardListFlags(caRecipientListCmd)
	caRecipientCreateCmd.Flags().String("name", "", "Recipient name")
	caRecipientUpdateCmd.Flags().String("name", "", "Recipient name")

	caRecipientCmd.AddCommand(caRecipientListCmd)
	caRecipientCmd.AddCommand(caRecipientGetCmd)
	caRecipientCmd.AddCommand(caRecipientCreateCmd)
	caRecipientCmd.AddCommand(caRecipientUpdateCmd)
	caRecipientCmd.AddCommand(caRecipientDeleteCmd)
	commissionCmd.AddCommand(caRecipientCmd)

	rootCmd.AddCommand(commissionCmd)
}
