package cmd

import (
	"context"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var bookingFunnelCmd = &cobra.Command{
	Use:     "booking-funnel",
	Short:   "Manage booking funnels",
	Aliases: []string{"bf"},
}

var bfListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List booking funnels",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner("/insuranceservice/v1/booking-funnels", []output.Column{
		{Header: "CODE"},
		{Header: "NAME"},
		{Header: "STATUS"},
		{Header: "CREATED"},
	}, []string{"code", "name", "status", "createdAt"}),
}

var bfGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get booking funnel",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner("/insuranceservice/v1/booking-funnels"),
}

var bfCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a booking funnel",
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

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/booking-funnels", body)
		if err != nil {
			return fmt.Errorf("creating booking funnel: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Booking funnel created: %s", str(result["code"]))
		return nil
	},
}

var bfUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a booking funnel",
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

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/booking-funnels/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating booking funnel: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Booking funnel %s updated.", args[0])
		return nil
	},
}

var bfDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a booking funnel",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner("/insuranceservice/v1/booking-funnels", "booking funnel"),
}

var bfVersionsCmd = &cobra.Command{
	Use:   "versions <code>",
	Short: "List booking funnel versions",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/booking-funnels/"+args[0]+"/versions", nil)
		if err != nil {
			return fmt.Errorf("listing booking funnel versions: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

var bfVersionGetCmd = &cobra.Command{
	Use:   "version <code> <version>",
	Short: "Get a specific booking funnel version",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Get(context.Background(), "/insuranceservice/v1/booking-funnels/"+args[0]+"/versions/"+args[1], nil)
		if err != nil {
			return fmt.Errorf("getting booking funnel version: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

func init() {
	addStandardListFlags(bfListCmd)

	bfCreateCmd.Flags().String("code", "", "Funnel code")
	bfCreateCmd.Flags().String("name", "", "Funnel name")

	bfUpdateCmd.Flags().String("name", "", "Funnel name")
	bfUpdateCmd.Flags().String("status", "", "Funnel status")

	bookingFunnelCmd.AddCommand(bfListCmd)
	bookingFunnelCmd.AddCommand(bfGetCmd)
	bookingFunnelCmd.AddCommand(bfCreateCmd)
	bookingFunnelCmd.AddCommand(bfUpdateCmd)
	bookingFunnelCmd.AddCommand(bfDeleteCmd)
	bookingFunnelCmd.AddCommand(bfVersionsCmd)
	bookingFunnelCmd.AddCommand(bfVersionGetCmd)
	rootCmd.AddCommand(bookingFunnelCmd)
}
