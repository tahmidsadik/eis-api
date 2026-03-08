package cmd

import (
	"context"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var namedRangeCmd = &cobra.Command{
	Use:     "named-range",
	Short:   "Manage named ranges",
	Aliases: []string{"nr"},
}

var nrListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List named ranges",
	Aliases: []string{"ls"},
	RunE: insuranceListRunner("/insuranceservice/v1/named-ranges", []output.Column{
		{Header: "ID"},
		{Header: "CODE"},
		{Header: "NAME"},
		{Header: "CREATED"},
	}, []string{"id", "code", "name", "createdAt"}),
}

var nrGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get named range",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner("/insuranceservice/v1/named-ranges"),
}

var nrCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a named range",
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

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/named-ranges", body)
		if err != nil {
			return fmt.Errorf("creating named range: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Named range created: %s", str(result["id"]))
		return nil
	},
}

var nrUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a named range",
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

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/named-ranges/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating named range: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Named range %s updated.", args[0])
		return nil
	},
}

var nrDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a named range",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner("/insuranceservice/v1/named-ranges", "named range"),
}

var nrRecordsCmd = &cobra.Command{
	Use:   "records <code>",
	Short: "List named range records",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/named-ranges/"+args[0]+"/records", query)
		if err != nil {
			return fmt.Errorf("listing named range records: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

func init() {
	addStandardListFlags(nrListCmd)

	nrCreateCmd.Flags().String("code", "", "Range code")
	nrCreateCmd.Flags().String("name", "", "Range name")

	nrUpdateCmd.Flags().String("name", "", "Range name")

	addStandardListFlags(nrRecordsCmd)

	namedRangeCmd.AddCommand(nrListCmd)
	namedRangeCmd.AddCommand(nrGetCmd)
	namedRangeCmd.AddCommand(nrCreateCmd)
	namedRangeCmd.AddCommand(nrUpdateCmd)
	namedRangeCmd.AddCommand(nrDeleteCmd)
	namedRangeCmd.AddCommand(nrRecordsCmd)
	rootCmd.AddCommand(namedRangeCmd)
}
