package cmd

import (
	"context"
	"fmt"
	"net/url"

	"eisapi/internal/client"
	"eisapi/internal/config"
	"eisapi/internal/output"

	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authentication management",
	Long:  "Password reset and other auth management operations.",
}

var authForgotPasswordCmd = &cobra.Command{
	Use:   "forgot-password <email>",
	Short: "Send a password reset email",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, _, err := config.CurrentContext(contextName)
		if err != nil {
			return err
		}

		apiClient := newUnauthClient(ctx, "authservice")

		body := map[string]string{"email": args[0]}
		resp, err := apiClient.Post(context.Background(), "/authservice/v1/forgot-password", body)
		if err != nil {
			return fmt.Errorf("forgot-password: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "sent", "email": args[0]})
		}

		output.PrintMessage("Password reset email sent to %s.", args[0])
		return nil
	},
}

var authVerifyResetCmd = &cobra.Command{
	Use:   "verify-reset-token <token>",
	Short: "Verify a password reset token",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, _, err := config.CurrentContext(contextName)
		if err != nil {
			return err
		}

		apiClient := newUnauthClient(ctx, "authservice")

		query := url.Values{"resetToken": {args[0]}}
		resp, err := apiClient.Get(context.Background(), "/authservice/v1/verify-reset-password", query)
		if err != nil {
			return fmt.Errorf("verify reset token: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Token is valid for email: %s", str(result["email"]))
		return nil
	},
}

var authResetPasswordCmd = &cobra.Command{
	Use:   "reset-password",
	Short: "Reset password with a reset token",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		token, _ := cmd.Flags().GetString("token")
		password, _ := cmd.Flags().GetString("password")

		if email == "" || token == "" || password == "" {
			return fmt.Errorf("--email, --token, and --password are all required")
		}

		ctx, _, err := config.CurrentContext(contextName)
		if err != nil {
			return err
		}

		apiClient := newUnauthClient(ctx, "authservice")

		body := map[string]string{
			"email":      email,
			"resetToken": token,
			"password":   password,
		}
		resp, err := apiClient.Post(context.Background(), "/authservice/v1/reset-password", body)
		if err != nil {
			return fmt.Errorf("reset password: %w", err)
		}
		resp.Body.Close()

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(map[string]string{"status": "reset", "email": email})
		}

		output.PrintMessage("Password reset successfully for %s.", email)
		return nil
	},
}

var authVerifyInviteCmd = &cobra.Command{
	Use:   "verify-invite <token>",
	Short: "Verify a user invitation token",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, _, err := config.CurrentContext(contextName)
		if err != nil {
			return err
		}

		apiClient := newUnauthClient(ctx, "authservice")

		query := url.Values{"token": {args[0]}}
		resp, err := apiClient.Get(context.Background(), "/authservice/v1/verify-invite", query)
		if err != nil {
			return fmt.Errorf("verify invite: %w", err)
		}

		result, err := client.DecodeJSON[map[string]any](resp)
		if err != nil {
			return err
		}

		format := output.ResolveFormat(outputFormat)
		if format == "json" {
			return output.PrintJSON(result)
		}

		output.PrintMessage("Invite token is valid.")
		return nil
	},
}

// newUnauthClient creates an API client without auth middleware (for public endpoints)
func newUnauthClient(ctx *config.Context, serviceName string) *client.APIClient {
	baseURL := ctx.ServiceURL(serviceName)
	return client.NewAPIClient(baseURL, nil)
}

func init() {
	authResetPasswordCmd.Flags().String("email", "", "User email (required)")
	authResetPasswordCmd.Flags().String("token", "", "Reset token from email (required)")
	authResetPasswordCmd.Flags().String("password", "", "New password (required)")

	authCmd.AddCommand(authForgotPasswordCmd)
	authCmd.AddCommand(authVerifyResetCmd)
	authCmd.AddCommand(authResetPasswordCmd)
	authCmd.AddCommand(authVerifyInviteCmd)
	rootCmd.AddCommand(authCmd)
}
