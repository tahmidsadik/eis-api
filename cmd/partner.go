package cmd

import (
	"context"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

// --- Partner Links ---

var partnerLinkCmd = &cobra.Command{
	Use:     "partner-link",
	Short:   "Manage partner links",
	Aliases: []string{"pl"},
}

var plListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List partner links",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner("/insuranceservice/v1/partner-link", []output.Column{
		{Header: "ID"},
		{Header: "PARTNER"},
		{Header: "ROLE"},
		{Header: "STATUS"},
		{Header: "CREATED"},
	}, []string{"id", "partnerCode", "roleCode", "status", "createdAt"}),
}

var plGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get partner link",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner("/insuranceservice/v1/partner-link"),
}

var plCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a partner link",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"partner-code": "partnerCode",
			"role-code":    "roleCode",
			"policy-code":  "policyCode",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/partner-link", body)
		if err != nil {
			return fmt.Errorf("creating partner link: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Partner link created: %s", str(result["id"]))
		return nil
	},
}

var plUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a partner link",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"partner-code": "partnerCode",
			"role-code":    "roleCode",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/partner-link/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating partner link: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Partner link %s updated.", args[0])
		return nil
	},
}

var plDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a partner link",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner("/insuranceservice/v1/partner-link", "partner link"),
}

var plUnlinkCmd = &cobra.Command{
	Use:   "unlink <id>",
	Short: "End a partner link",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Patch(context.Background(), "/insuranceservice/v1/partner-link/"+args[0]+"/unlink", nil)
		if err != nil {
			return fmt.Errorf("unlinking partner: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Partner link %s ended.", args[0])
		return nil
	},
}

// --- Partner Roles ---

var partnerRoleCmd = &cobra.Command{
	Use:     "partner-role",
	Short:   "Manage partner roles",
	Aliases: []string{"pr"},
}

var prListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List partner roles",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner("/insuranceservice/v1/partner-roles", []output.Column{
		{Header: "CODE"},
		{Header: "NAME"},
		{Header: "DESCRIPTION"},
	}, []string{"code", "name", "description"}),
}

var prGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get partner role",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner("/insuranceservice/v1/partner-roles"),
}

var prCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a partner role",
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

		resp, err := apiClient.Post(context.Background(), "/insuranceservice/v1/partner-roles", body)
		if err != nil {
			return fmt.Errorf("creating partner role: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Partner role created: %s", str(result["code"]))
		return nil
	},
}

var prUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update a partner role",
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

		resp, err := apiClient.Put(context.Background(), "/insuranceservice/v1/partner-roles/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating partner role: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Partner role %s updated.", args[0])
		return nil
	},
}

var prDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete a partner role",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner("/insuranceservice/v1/partner-roles", "partner role"),
}

func init() {
	// Partner links
	addStandardListFlags(plListCmd)

	plCreateCmd.Flags().String("partner-code", "", "Partner code")
	plCreateCmd.Flags().String("role-code", "", "Role code")
	plCreateCmd.Flags().String("policy-code", "", "Policy code")

	plUpdateCmd.Flags().String("partner-code", "", "Partner code")
	plUpdateCmd.Flags().String("role-code", "", "Role code")

	partnerLinkCmd.AddCommand(plListCmd)
	partnerLinkCmd.AddCommand(plGetCmd)
	partnerLinkCmd.AddCommand(plCreateCmd)
	partnerLinkCmd.AddCommand(plUpdateCmd)
	partnerLinkCmd.AddCommand(plDeleteCmd)
	partnerLinkCmd.AddCommand(plUnlinkCmd)
	rootCmd.AddCommand(partnerLinkCmd)

	// Partner roles
	addStandardListFlags(prListCmd)

	prCreateCmd.Flags().String("code", "", "Role code")
	prCreateCmd.Flags().String("name", "", "Role name")
	prCreateCmd.Flags().String("description", "", "Role description")

	prUpdateCmd.Flags().String("name", "", "Role name")
	prUpdateCmd.Flags().String("description", "", "Role description")

	partnerRoleCmd.AddCommand(prListCmd)
	partnerRoleCmd.AddCommand(prGetCmd)
	partnerRoleCmd.AddCommand(prCreateCmd)
	partnerRoleCmd.AddCommand(prUpdateCmd)
	partnerRoleCmd.AddCommand(prDeleteCmd)
	rootCmd.AddCommand(partnerRoleCmd)
}
