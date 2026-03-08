package cmd

import (
	"eisapi/internal/auth"
	"eisapi/internal/config"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Clear stored authentication tokens",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, ctxName, err := config.CurrentContext(contextName)
		if err != nil {
			return err
		}

		store := auth.NewTokenStore()

		// Try to call the auth service logout endpoint
		tokens, _ := store.Load(ctxName)
		if tokens != nil && tokens.Username != "" {
			client := auth.NewAuthClient(ctx.ServiceURL("authservice"))
			// Best-effort: don't fail if the server logout fails
			client.Logout(tokens.Username)
		}

		// Clear local tokens
		if err := store.Clear(ctxName); err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{
				"status":  "logged_out",
				"context": ctxName,
			})
		}

		output.PrintMessage("Logged out from context %q.", ctxName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
