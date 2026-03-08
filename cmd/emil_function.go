package cmd

import (
	"context"
	"fmt"

	"eisapi/internal/client"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

const emilFuncBasePath = "/insuranceservice/v1/emil-functions"

var emilFuncCmd = &cobra.Command{
	Use:     "emil-function",
	Short:   "Manage Emil functions",
	Aliases: []string{"ef"},
}

var efListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List Emil functions",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner(emilFuncBasePath, []output.Column{
		{Header: "ID"},
		{Header: "SLUG"},
		{Header: "NAME"},
		{Header: "STATUS"},
	}, []string{"id", "slug", "name", "status"}),
}

var efGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get Emil function",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner(emilFuncBasePath),
}

var efCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an Emil function",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"name": "name",
			"slug": "slug",
			"code": "code",
			"type": "type",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), emilFuncBasePath, body)
		if err != nil {
			return fmt.Errorf("creating Emil function: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Emil function created: %s", str(result["id"]))
		return nil
	},
}

var efUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an Emil function",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"name": "name",
			"slug": "slug",
			"code": "code",
			"type": "type",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), emilFuncBasePath+"/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating Emil function: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Emil function %s updated.", args[0])
		return nil
	},
}

var efDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an Emil function",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner(emilFuncBasePath, "Emil function"),
}

var efExecuteCmd = &cobra.Command{
	Use:   "execute <slug>",
	Short: "Execute an Emil function",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), emilFuncBasePath+"/"+args[0]+"/execute", nil)
		if err != nil {
			return fmt.Errorf("executing Emil function: %w", err)
		}

		result, err := client.DecodeJSON[any](resp)
		if err != nil {
			return err
		}

		return output.PrintJSON(result)
	},
}

// Emil function secrets
var efSecretCmd = &cobra.Command{
	Use:   "secret",
	Short: "Manage Emil function secrets",
}

var efSecretListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List Emil function secrets",
	Aliases: []string{"ls"},
	RunE:    insuranceListRunner(emilFuncBasePath+"/secrets", []output.Column{
		{Header: "NAME"},
		{Header: "CREATED"},
	}, []string{"name", "createdAt"}),
}

var efSecretGetCmd = &cobra.Command{
	Use:   "get <name>",
	Short: "Get Emil function secret",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceGetRunner(emilFuncBasePath + "/secrets"),
}

var efSecretCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an Emil function secret",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSON(cmd, map[string]string{
			"name":  "name",
			"value": "value",
		})
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), emilFuncBasePath+"/secrets", body)
		if err != nil {
			return fmt.Errorf("creating secret: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Secret created: %s", str(result["name"]))
		return nil
	},
}

var efSecretUpdateCmd = &cobra.Command{
	Use:   "update <name>",
	Short: "Update an Emil function secret",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(insuranceServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"value": "value",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update")
		}

		resp, err := apiClient.Put(context.Background(), emilFuncBasePath+"/secrets/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating secret: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Secret %s updated.", args[0])
		return nil
	},
}

var efSecretDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete an Emil function secret",
	Args:  cobra.ExactArgs(1),
	RunE:  insuranceDeleteRunner(emilFuncBasePath+"/secrets", "secret"),
}

func init() {
	addStandardListFlags(efListCmd)

	efCreateCmd.Flags().String("name", "", "Function name")
	efCreateCmd.Flags().String("slug", "", "Function slug")
	efCreateCmd.Flags().String("code", "", "Function code")
	efCreateCmd.Flags().String("type", "", "Function type")

	efUpdateCmd.Flags().String("name", "", "Function name")
	efUpdateCmd.Flags().String("slug", "", "Function slug")
	efUpdateCmd.Flags().String("code", "", "Function code")
	efUpdateCmd.Flags().String("type", "", "Function type")

	addStandardListFlags(efSecretListCmd)
	efSecretCreateCmd.Flags().String("name", "", "Secret name")
	efSecretCreateCmd.Flags().String("value", "", "Secret value")
	efSecretUpdateCmd.Flags().String("value", "", "Secret value")

	emilFuncCmd.AddCommand(efListCmd)
	emilFuncCmd.AddCommand(efGetCmd)
	emilFuncCmd.AddCommand(efCreateCmd)
	emilFuncCmd.AddCommand(efUpdateCmd)
	emilFuncCmd.AddCommand(efDeleteCmd)
	emilFuncCmd.AddCommand(efExecuteCmd)

	efSecretCmd.AddCommand(efSecretListCmd)
	efSecretCmd.AddCommand(efSecretGetCmd)
	efSecretCmd.AddCommand(efSecretCreateCmd)
	efSecretCmd.AddCommand(efSecretUpdateCmd)
	efSecretCmd.AddCommand(efSecretDeleteCmd)
	emilFuncCmd.AddCommand(efSecretCmd)

	rootCmd.AddCommand(emilFuncCmd)
}
