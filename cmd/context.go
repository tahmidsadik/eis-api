package cmd

import (
	"fmt"

	"eisapi/internal/config"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var contextCmd = &cobra.Command{
	Use:   "context",
	Short: "Manage connection contexts",
	Long:  "Create, list, switch, and delete named connection profiles (tenant + user + environment).",
}

var contextCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new context",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		baseURL, _ := cmd.Flags().GetString("base-url")
		username, _ := cmd.Flags().GetString("username")
		tenant, _ := cmd.Flags().GetString("tenant")
		env, _ := cmd.Flags().GetString("environment")

		// Auto-set base URL from environment if not explicitly provided
		if !cmd.Flags().Changed("base-url") {
			defaultURL, err := config.DefaultBaseURL(env)
			if err != nil {
				return err
			}
			baseURL = defaultURL
		}

		ctx := config.Context{
			BaseURL:     baseURL,
			Username:    username,
			Tenant:      tenant,
			Environment: env,
		}

		if err := config.CreateContext(name, ctx); err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]any{
				"status":  "created",
				"context": name,
			})
		}

		output.PrintMessage("Context %q created and set as current.", name)
		return nil
	},
}

var contextListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all contexts",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.ListContexts()
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(cfg)
		}

		if len(cfg.Contexts) == 0 {
			output.PrintMessage("No contexts configured. Run 'eisapi context create' to add one.")
			return nil
		}

		columns := []output.Column{
			{Header: " "},
			{Header: "NAME"},
			{Header: "TENANT"},
			{Header: "USER"},
			{Header: "ENVIRONMENT"},
			{Header: "BASE URL"},
		}

		var rows [][]string
		for name, ctx := range cfg.Contexts {
			rows = append(rows, []string{
				output.ActiveMarker(name == cfg.CurrentContext),
				name,
				ctx.Tenant,
				ctx.Username,
				ctx.Environment,
				ctx.BaseURL,
			})
		}

		output.PrintTable(columns, rows)
		return nil
	},
}

var contextSetCmd = &cobra.Command{
	Use:   "set <name>",
	Short: "Switch to a different context",
	Aliases: []string{"use"},
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		if err := config.SetContext(name); err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"current_context": name})
		}

		output.PrintMessage("Switched to context %q.", name)
		return nil
	},
}

var contextDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a context",
	Aliases: []string{"rm"},
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		if err := config.DeleteContext(name); err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "deleted", "context": name})
		}

		output.PrintMessage("Context %q deleted.", name)
		return nil
	},
}

var contextCurrentCmd = &cobra.Command{
	Use:   "current",
	Short: "Show the current context",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		if cfg.CurrentContext == "" {
			return fmt.Errorf("no context set. Run 'eisapi context create' first")
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"current_context": cfg.CurrentContext})
		}

		output.PrintMessage("%s", cfg.CurrentContext)
		return nil
	},
}

func init() {
	contextCreateCmd.Flags().String("base-url", "", "Base URL override (auto-detected from environment)")
	contextCreateCmd.Flags().String("username", "", "Default username for this context")
	contextCreateCmd.Flags().String("tenant", "", "Tenant name")
	contextCreateCmd.Flags().String("environment", "local", "Environment: local, test, prod")

	contextCmd.AddCommand(contextCreateCmd)
	contextCmd.AddCommand(contextListCmd)
	contextCmd.AddCommand(contextSetCmd)
	contextCmd.AddCommand(contextDeleteCmd)
	contextCmd.AddCommand(contextCurrentCmd)
	rootCmd.AddCommand(contextCmd)
}
