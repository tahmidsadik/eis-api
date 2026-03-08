package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	outputFormat string
	contextName  string
	verbose      bool
	jsonInput    string
)

var rootCmd = &cobra.Command{
	Use:   "eisapi",
	Short: "CLI for the EIS Platform REST APIs",
	Long:  "eisapi is a command-line tool for interacting with EIS Platform microservices.\nIt supports both interactive (TUI) and machine-readable (JSON) output.",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() error {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
	}
	return err
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "", "Output format: json, table, yaml (default: auto-detect)")
	rootCmd.PersistentFlags().StringVarP(&contextName, "context", "c", "", "Use a specific context (overrides current)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose/debug output")
	rootCmd.PersistentFlags().StringVar(&jsonInput, "json", "", "JSON payload for create/update commands (use - for stdin)")

	viper.BindPFlag("output", rootCmd.PersistentFlags().Lookup("output"))
	viper.BindPFlag("context", rootCmd.PersistentFlags().Lookup("context"))
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
}

func initConfig() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error finding home directory:", err)
		os.Exit(1)
	}

	configDir := home + "/.eisapi"
	if err := os.MkdirAll(configDir, 0700); err != nil {
		fmt.Fprintln(os.Stderr, "Error creating config directory:", err)
		os.Exit(1)
	}

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configDir)
	viper.SetEnvPrefix("EISAPI")
	viper.AutomaticEnv()

	// Read config file if it exists; ignore "not found" errors
	viper.ReadInConfig()
}
