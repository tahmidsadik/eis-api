package cmd

import (
	"fmt"
	"time"

	"eisapi/internal/auth"
	"eisapi/internal/config"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current authentication status",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, ctxName, err := config.CurrentContext(contextName)
		if err != nil {
			return err
		}

		store := auth.NewTokenStore()
		tokens, err := store.Load(ctxName)
		if err != nil {
			return fmt.Errorf("loading tokens: %w", err)
		}

		tokenStatus := "not authenticated"
		var expiresAt string
		var ttl string

		if tokens != nil && tokens.AccessToken != "" {
			if tokens.IsExpired() {
				tokenStatus = "expired"
			} else {
				remaining := tokens.TimeUntilExpiry().Round(time.Minute)
				tokenStatus = "valid"
				expiresAt = tokens.ExpiresAt.Format(time.RFC822)
				ttl = fmt.Sprintf("in %s", remaining)
			}
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			result := map[string]any{
				"context":     ctxName,
				"base_url":    ctx.BaseURL,
				"tenant":      ctx.Tenant,
				"environment": ctx.Environment,
				"token":       tokenStatus,
			}
			if tokens != nil {
				result["username"] = tokens.Username
				result["expires_at"] = tokens.ExpiresAt.Format(time.RFC3339)
				result["permissions"] = tokens.Permissions
			}
			return output.PrintJSON(result)
		}

		output.PrintMessage("Auth Status")
		output.PrintMessage("───────────")
		output.PrintMessage("  Context:     %s", ctxName)
		output.PrintMessage("  Tenant:      %s", ctx.Tenant)
		output.PrintMessage("  Base URL:    %s", ctx.BaseURL)
		output.PrintMessage("  Environment: %s", ctx.Environment)

		if tokens != nil && tokens.Username != "" {
			output.PrintMessage("  User:        %s", tokens.Username)
		}

		if tokenStatus == "valid" {
			output.PrintMessage("  Token:       valid (expires %s, %s)", expiresAt, ttl)
		} else {
			output.PrintMessage("  Token:       %s", tokenStatus)
		}

		if tokens != nil && tokens.Permissions != "" {
			output.PrintMessage("  Permissions: %s", tokens.Permissions)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
