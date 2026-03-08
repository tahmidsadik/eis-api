package cmd

import (
	"context"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var insuredObjectCmd = &cobra.Command{
	Use:     "insured-object",
	Short:   "Manage insured objects",
	Aliases: []string{"io"},
}

var ioListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List insured objects",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner("/insuranceservice/v1/insured-objects", []output.Column{
		{Header: "ID"},
		{Header: "NAME"},
		{Header: "TYPE"},
		{Header: "CREATED"},
	}, []string{"id", "name", "type", "createdAt"}),
}

var ioGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get insured object",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner("/insuranceservice/v1/insured-objects"),
}

var ioCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an insured object",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"name": "name",
			"type": "type",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/insured-objects", body)
		if err != nil {
			return fmt.Errorf("creating insured object: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Insured object created: %s", str(result["id"]))
		return nil
	},
}

var ioDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an insured object",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner("/insuranceservice/v1/insured-objects", "insured object"),
}

var insuredObjectTypesCmd = &cobra.Command{
	Use:   "insured-object-type",
	Short: "Manage insured object types",
	Aliases: []string{"iot"},
}

var iotListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List insured object types",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner("/insuranceservice/v1/insured-object-types", []output.Column{
		{Header: "CODE"},
		{Header: "NAME"},
	}, []string{"code", "name"}),
}

func init() {
	addStandardListFlags(ioListCmd)

	ioCreateCmd.Flags().String("name", "", "Object name")
	ioCreateCmd.Flags().String("type", "", "Object type")

	insuredObjectCmd.AddCommand(ioListCmd)
	insuredObjectCmd.AddCommand(ioGetCmd)
	insuredObjectCmd.AddCommand(ioCreateCmd)
	insuredObjectCmd.AddCommand(ioDeleteCmd)
	rootCmd.AddCommand(insuredObjectCmd)

	addStandardListFlags(iotListCmd)

	insuredObjectTypesCmd.AddCommand(iotListCmd)
	rootCmd.AddCommand(insuredObjectTypesCmd)
}
