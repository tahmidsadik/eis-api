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

var productCmd = &cobra.Command{
	Use:     "product",
	Short:   "Manage products",
	Aliases: []string{"prod"},
}

var productListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List products",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/insuranceservice/v1/products", query)
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/products", query)
		if err != nil {
			return fmt.Errorf("listing products: %w", err)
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
			{Header: "STATUS"},
			{Header: "CREATED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["id"]),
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

var productGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get product by code",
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

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/products/code/"+args[0], query)
		if err != nil {
			return fmt.Errorf("getting product: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Product Details")
		output.PrintMessage("───────────────")
		for _, field := range []struct{ label, key string }{
			{"ID", "id"},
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

var productCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a product",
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

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/products", body)
		if err != nil {
			return fmt.Errorf("creating product: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Product created: %s", str(result["code"]))
		return nil
	},
}

var productUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a product",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"name":        "name",
			"description": "description",
			"status":      "status",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/products/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating product: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Product %s updated.", args[0])
		return nil
	},
}

var productDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a product",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/insuranceservice/v1/products/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting product: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "id": args[0]})
		}

		output.PrintMessage("Product %s deleted.", args[0])
		return nil
	},
}

// Product versions
var productVersionCmd = &cobra.Command{
	Use:     "product-version",
	Short:   "Manage product versions",
	Aliases: []string{"pv"},
}

var productVersionGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get product version",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/product-versions/"+args[0], nil)
		if err != nil {
			return fmt.Errorf("getting product version: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var productVersionUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update product version",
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

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/product-versions/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating product version: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Product version %s updated.", args[0])
		return nil
	},
}

// Product fields
var productFieldCmd = &cobra.Command{
	Use:     "product-field",
	Short:   "Manage product fields",
	Aliases: []string{"pf"},
}

var productFieldListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List product fields",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/insuranceservice/v1/product-fields", query)
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/product-fields", query)
		if err != nil {
			return fmt.Errorf("listing product fields: %w", err)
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
			{Header: "TYPE"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["id"]),
				str(item["code"]),
				str(item["name"]),
				str(item["type"]),
			})
		}

		output.PrintTable(columns, rows)
		return nil
	},
}

var productFieldGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get product field",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/product-fields/"+args[0], nil)
		if err != nil {
			return fmt.Errorf("getting product field: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var productFieldCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a product field",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"code": "code",
			"name": "name",
			"type": "type",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/product-fields", body)
		if err != nil {
			return fmt.Errorf("creating product field: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Product field created: %s", str(result["id"]))
		return nil
	},
}

var productFieldUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a product field",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"name": "name",
			"type": "type",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/product-fields/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating product field: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Product field %s updated.", args[0])
		return nil
	},
}

var productFieldDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a product field",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/insuranceservice/v1/product-fields/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting product field: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "id": args[0]})
		}

		output.PrintMessage("Product field %s deleted.", args[0])
		return nil
	},
}

var productFieldTypesCmd = &cobra.Command{
	Use:   "types",
	Short: "List product field types",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/product-fields/types", nil)
		if err != nil {
			return fmt.Errorf("listing product field types: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var productFieldReorderCmd = &cobra.Command{
	Use:   "reorder",
	Short: "Reorder product fields",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"source-id":      "sourceId",
			"destination-id": "destinationId",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/product-fields/reorder", body)
		if err != nil {
			return fmt.Errorf("reordering product fields: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

// Product factors
var productFactorCmd = &cobra.Command{
	Use:     "product-factor",
	Short:   "Manage product factors",
	Aliases: []string{"pfactor"},
}

var productFactorListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List product factors",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/insuranceservice/v1/product-factors", query)
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/product-factors", query)
		if err != nil {
			return fmt.Errorf("listing product factors: %w", err)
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
			{Header: "PRODUCT"},
			{Header: "CREATED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			rows = append(rows, []string{
				str(item["id"]),
				str(item["name"]),
				str(item["productCode"]),
				str(item["createdAt"]),
			})
		}

		output.PrintTable(columns, rows)
		return nil
	},
}

var productFactorGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get product factor",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/product-factors/"+args[0], nil)
		if err != nil {
			return fmt.Errorf("getting product factor: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var productFactorDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a product factor",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/insuranceservice/v1/product-factors/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting product factor: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "id": args[0]})
		}

		output.PrintMessage("Product factor %s deleted.", args[0])
		return nil
	},
}

var productFactorForVersionCmd = &cobra.Command{
	Use:   "for-version",
	Short: "List product factors for a version",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		query := url.Values{}
		if v, _ := cmd.Flags().GetString("product-version-id"); v != "" {
			query.Set("productVersionId", v)
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/product-factors/for-version", query)
		if err != nil {
			return fmt.Errorf("listing product factors for version: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var productFactorValuesCmd = &cobra.Command{
	Use:   "values",
	Short: "Get product factor values",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		query := url.Values{}
		if v, _ := cmd.Flags().GetString("product-factor-id"); v != "" {
			query.Set("productFactorId", v)
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/product-factors/values", query)
		if err != nil {
			return fmt.Errorf("getting product factor values: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

func init() {
	// Products
	addStandardListFlags(productListCmd)

	productGetCmd.Flags().String("expand", "", "Expand nested fields")

	productCreateCmd.Flags().String("code", "", "Product code")
	productCreateCmd.Flags().String("name", "", "Product name")
	productCreateCmd.Flags().String("description", "", "Product description")

	productUpdateCmd.Flags().String("name", "", "Product name")
	productUpdateCmd.Flags().String("description", "", "Product description")
	productUpdateCmd.Flags().String("status", "", "Product status")

	productCmd.AddCommand(productListCmd)
	productCmd.AddCommand(productGetCmd)
	productCmd.AddCommand(productCreateCmd)
	productCmd.AddCommand(productUpdateCmd)
	productCmd.AddCommand(productDeleteCmd)
	rootCmd.AddCommand(productCmd)

	// Product versions
	productVersionUpdateCmd.Flags().String("name", "", "Version name")
	productVersionUpdateCmd.Flags().String("status", "", "Version status")

	productVersionCmd.AddCommand(productVersionGetCmd)
	productVersionCmd.AddCommand(productVersionUpdateCmd)
	rootCmd.AddCommand(productVersionCmd)

	// Product fields
	addStandardListFlags(productFieldListCmd)

	productFieldCreateCmd.Flags().String("code", "", "Field code")
	productFieldCreateCmd.Flags().String("name", "", "Field name")
	productFieldCreateCmd.Flags().String("type", "", "Field type")

	productFieldUpdateCmd.Flags().String("name", "", "Field name")
	productFieldUpdateCmd.Flags().String("type", "", "Field type")

	productFieldReorderCmd.Flags().String("source-id", "", "Source field ID")
	productFieldReorderCmd.Flags().String("destination-id", "", "Destination field ID")

	productFieldCmd.AddCommand(productFieldListCmd)
	productFieldCmd.AddCommand(productFieldGetCmd)
	productFieldCmd.AddCommand(productFieldCreateCmd)
	productFieldCmd.AddCommand(productFieldUpdateCmd)
	productFieldCmd.AddCommand(productFieldDeleteCmd)
	productFieldCmd.AddCommand(productFieldTypesCmd)
	productFieldCmd.AddCommand(productFieldReorderCmd)
	rootCmd.AddCommand(productFieldCmd)

	// Product factors
	addStandardListFlags(productFactorListCmd)

	productFactorForVersionCmd.Flags().String("product-version-id", "", "Product version ID")
	productFactorValuesCmd.Flags().String("product-factor-id", "", "Product factor ID")

	productFactorCmd.AddCommand(productFactorListCmd)
	productFactorCmd.AddCommand(productFactorGetCmd)
	productFactorCmd.AddCommand(productFactorDeleteCmd)
	productFactorCmd.AddCommand(productFactorForVersionCmd)
	productFactorCmd.AddCommand(productFactorValuesCmd)
	rootCmd.AddCommand(productFactorCmd)
}
