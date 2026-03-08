package cmd

import (
	"context"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var premiumFormulaCmd = &cobra.Command{
	Use:     "premium-formula",
	Short:   "Manage premium formulas",
	Aliases: []string{"pmf"},
}

var pmfListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List premium formulas",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner("/insuranceservice/v1/premium-formulas", []output.Column{
		{Header: "ID"},
		{Header: "NAME"},
		{Header: "PRODUCT"},
		{Header: "CREATED"},
	}, []string{"id", "name", "productCode", "createdAt"}),
}

var pmfGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get premium formula",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner("/insuranceservice/v1/premium-formulas"),
}

var pmfCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a premium formula",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"name":    "name",
			"formula": "formula",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/premium-formulas", body)
		if err != nil {
			return fmt.Errorf("creating premium formula: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Premium formula created: %s", str(result["id"]))
		return nil
	},
}

var pmfUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a premium formula",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"name":    "name",
			"formula": "formula",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/premium-formulas/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating premium formula: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Premium formula %s updated.", args[0])
		return nil
	},
}

var pmfDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a premium formula",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner("/insuranceservice/v1/premium-formulas", "premium formula"),
}

var pmfReorderCmd = &cobra.Command{
	Use:   "reorder",
	Short: "Reorder premium formulas",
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

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/premium-formulas/reorder", body)
		if err != nil {
			return fmt.Errorf("reordering premium formulas: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

func init() {
	addStandardListFlags(pmfListCmd)

	pmfCreateCmd.Flags().String("name", "", "Formula name")
	pmfCreateCmd.Flags().String("formula", "", "Formula expression")

	pmfUpdateCmd.Flags().String("name", "", "Formula name")
	pmfUpdateCmd.Flags().String("formula", "", "Formula expression")

	pmfReorderCmd.Flags().String("source-id", "", "Source formula ID")
	pmfReorderCmd.Flags().String("destination-id", "", "Destination formula ID")

	premiumFormulaCmd.AddCommand(pmfListCmd)
	premiumFormulaCmd.AddCommand(pmfGetCmd)
	premiumFormulaCmd.AddCommand(pmfCreateCmd)
	premiumFormulaCmd.AddCommand(pmfUpdateCmd)
	premiumFormulaCmd.AddCommand(pmfDeleteCmd)
	premiumFormulaCmd.AddCommand(pmfReorderCmd)
	rootCmd.AddCommand(premiumFormulaCmd)
}
