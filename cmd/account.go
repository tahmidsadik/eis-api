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

const accountServiceName = "accountservice"

var accountCmd = &cobra.Command{
	Use:     "account",
	Short:   "Manage accounts (policyholders)",
	Aliases: []string{"acc"},
}

var accountListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List accounts",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(accountServiceName)
		if err != nil {
			return err
		}

		query := standardListQuery(cmd)

		if pageAll, _ := cmd.Flags().GetBool("page-all"); pageAll {
			return streamAllPages(apiClient, "/accountservice/v1/accounts", query)
		}

		resp, err := apiClient.Get(context.Background(), "/accountservice/v1/accounts", query)
		if err != nil {
			return fmt.Errorf("listing accounts: %w", err)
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
			{Header: "EMAIL"},
			{Header: "TYPE"},
			{Header: "CREATED"},
		}

		var rows [][]string
		for _, item := range result.Items {
			name := str(item["firstName"]) + " " + str(item["lastName"])
			if str(item["type"]) == "org" {
				name = str(item["companyName"])
			}
			rows = append(rows, []string{
				str(item["code"]),
				name,
				str(item["email"]),
				str(item["type"]),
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

var accountGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get account details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(accountServiceName)
		if err != nil {
			return err
		}

		expand, _ := cmd.Flags().GetString("expand")
		query := url.Values{}
		if expand != "" {
			query.Set("expand", expand)
		}

		resp, err := apiClient.Get(context.Background(), "/accountservice/v1/accounts/"+args[0], query)
		if err != nil {
			return fmt.Errorf("getting account: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Account Details")
		output.PrintMessage("───────────────")
		for _, field := range []struct{ label, key string }{
			{"Code", "code"},
			{"Account #", "accountNumber"},
			{"Type", "type"},
			{"Title", "title"},
			{"First Name", "firstName"},
			{"Last Name", "lastName"},
			{"Company", "companyName"},
			{"Email", "email"},
			{"Gender", "gender"},
			{"Phone", "phone"},
			{"Birth Date", "birthDate"},
			{"Street", "street"},
			{"House #", "houseNumber"},
			{"Zip Code", "zipCode"},
			{"City", "city"},
			{"Created", "createdAt"},
			{"Updated", "updatedAt"},
		} {
			if v, ok := result[field.key]; ok && v != nil && str(v) != "" {
				output.PrintMessage("  %-14s %v", field.label+":", v)
			}
		}
		return nil
	},
}

var accountCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new account",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(accountServiceName)
		if err != nil {
			return err
		}

		accountFlagToKey := map[string]string{
			"first-name": "firstName", "last-name": "lastName",
			"email": "email", "gender": "gender",
			"street": "street", "house-number": "houseNumber",
			"zip-code": "zipCode", "city": "city",
			"account-number": "accountNumber", "title": "title",
			"birth-date": "birthDate", "phone": "phone",
			"type": "type", "company-name": "companyName",
		}

		if jsonInput == "" {
			for _, f := range []string{"first-name", "last-name", "email", "gender", "street", "house-number", "zip-code", "city"} {
				val, _ := cmd.Flags().GetString(f)
				if val == "" {
					return fmt.Errorf("--%s is required", f)
				}
			}
		}

		body, err := buildBodyWithJSON(cmd, accountFlagToKey)
		if err != nil {
			return err
		}

		resp, err := apiClient.Post(context.Background(), "/accountservice/v1/accounts", body)
		if err != nil {
			return fmt.Errorf("creating account: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		code := ""
		if acc, ok := result["account"].(map[string]any); ok {
			code = str(acc["code"])
		}
		output.PrintMessage("Account created: %s", code)
		return nil
	},
}

var accountUpdateCmd = &cobra.Command{
	Use:   "update <code>",
	Short: "Update an account",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(accountServiceName)
		if err != nil {
			return err
		}

		body, err := buildBodyWithJSONChanged(cmd, map[string]string{
			"first-name":     "firstName",
			"last-name":      "lastName",
			"email":          "email",
			"gender":         "gender",
			"street":         "street",
			"house-number":   "houseNumber",
			"zip-code":       "zipCode",
			"city":           "city",
			"account-number": "accountNumber",
			"title":          "title",
			"birth-date":     "birthDate",
			"phone":          "phone",
			"type":           "type",
			"company-name":   "companyName",
		})
		if err != nil {
			return err
		}

		if len(body) == 0 {
			return fmt.Errorf("no fields to update; use flags like --first-name, --email, etc.")
		}

		resp, err := apiClient.Put(context.Background(), "/accountservice/v1/accounts/"+args[0], body)
		if err != nil {
			return fmt.Errorf("updating account: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Account %s updated.", args[0])
		return nil
	},
}

var accountDeleteCmd = &cobra.Command{
	Use:   "delete <code>",
	Short: "Delete an account",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiClient, err := newServiceClient(accountServiceName)
		if err != nil {
			return err
		}

		resp, err := apiClient.Delete(context.Background(), "/accountservice/v1/accounts/"+args[0])
		if err != nil {
			return fmt.Errorf("deleting account: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "code": args[0]})
		}

		output.PrintMessage("Account %s deleted.", args[0])
		return nil
	},
}

func addAccountMutationFlags(cmd *cobra.Command) {
	cmd.Flags().String("first-name", "", "First name")
	cmd.Flags().String("last-name", "", "Last name")
	cmd.Flags().String("email", "", "Email address")
	cmd.Flags().String("gender", "", "Gender: male, female, unspecified")
	cmd.Flags().String("street", "", "Street")
	cmd.Flags().String("house-number", "", "House number")
	cmd.Flags().String("zip-code", "", "Zip code")
	cmd.Flags().String("city", "", "City")
	cmd.Flags().String("account-number", "", "Account number")
	cmd.Flags().String("title", "", "Title: Dr., Dr. med., Prof.")
	cmd.Flags().String("birth-date", "", "Birth date (ISO format)")
	cmd.Flags().String("phone", "", "Phone number")
	cmd.Flags().String("type", "", "Account type: person, org")
	cmd.Flags().String("company-name", "", "Company name (required for type org)")
}

func init() {
	addStandardListFlags(accountListCmd)

	accountGetCmd.Flags().String("expand", "", "Expand nested fields (e.g., policies)")

	addAccountMutationFlags(accountCreateCmd)
	addAccountMutationFlags(accountUpdateCmd)

	accountCmd.AddCommand(accountListCmd)
	accountCmd.AddCommand(accountGetCmd)
	accountCmd.AddCommand(accountCreateCmd)
	accountCmd.AddCommand(accountUpdateCmd)
	accountCmd.AddCommand(accountDeleteCmd)
	rootCmd.AddCommand(accountCmd)
}
