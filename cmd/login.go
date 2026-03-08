package cmd

import (
	"fmt"
	"time"

	"eisapi/internal/auth"
	"eisapi/internal/config"
	"eisapi/internal/output"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with an EIS environment",
	Long:  "Login to an EIS environment. Uses interactive prompts when running in a terminal, or --username/--password flags for scripted use.",
	RunE: func(cmd *cobra.Command, args []string) error {
		username, _ := cmd.Flags().GetString("username")
		password, _ := cmd.Flags().GetString("password")

		// Get current context
		ctx, ctxName, err := config.CurrentContext(contextName)
		if err != nil {
			return err
		}

		// If no username flag, use context's default username
		if username == "" {
			username = ctx.Username
		}

		// Interactive mode: prompt for missing credentials
		if output.IsInteractive() && (username == "" || password == "") {
			form := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().
						Title("Username").
						Value(&username).
						Validate(func(s string) error {
							if s == "" {
								return fmt.Errorf("username is required")
							}
							return nil
						}),
					huh.NewInput().
						Title("Password").
						EchoMode(huh.EchoModePassword).
						Value(&password).
						Validate(func(s string) error {
							if s == "" {
								return fmt.Errorf("password is required")
							}
							return nil
						}),
				),
			)
			if err := form.Run(); err != nil {
				return fmt.Errorf("login cancelled")
			}
		}

		if username == "" || password == "" {
			return fmt.Errorf("--username and --password are required in non-interactive mode")
		}

		// Perform login
		client := auth.NewAuthClient(ctx.ServiceURL("authservice"))
		resp, err := client.Login(username, password)
		if err != nil {
			return fmt.Errorf("login failed: %w", err)
		}

		// Parse token expiry
		expiry, err := auth.ParseJWTExpiry(resp.AccessToken)
		if err != nil {
			return fmt.Errorf("parsing token expiry: %w", err)
		}

		// Store tokens
		store := auth.NewTokenStore()
		tokens := &auth.TokenPair{
			AccessToken:  resp.AccessToken,
			RefreshToken: resp.RefreshToken,
			ExpiresAt:    expiry,
			Username:     username,
			Permissions:  resp.Permissions,
		}

		if err := store.Save(ctxName, tokens); err != nil {
			return fmt.Errorf("saving tokens: %w", err)
		}

		// Output
		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]any{
				"status":     "ok",
				"context":    ctxName,
				"username":   username,
				"expires_at": expiry.Format(time.RFC3339),
			})
		}

		ttl := time.Until(expiry).Round(time.Minute)
		output.PrintMessage("Logged in successfully.\n")
		output.PrintMessage("  Context:   %s", ctxName)
		output.PrintMessage("  User:      %s", username)
		output.PrintMessage("  Expires:   %s (in %s)", expiry.Format(time.RFC822), ttl)
		return nil
	},
}

func init() {
	loginCmd.Flags().String("username", "", "Username (email)")
	loginCmd.Flags().String("password", "", "Password")
	rootCmd.AddCommand(loginCmd)
}
