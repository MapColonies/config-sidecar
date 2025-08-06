package cmd

import (
	_ "embed"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

//go:embed "config.schema.json"
var embeddedSchema []byte

const cliVersion = "v1.0.0"

// CommandConfig holds configuration for command creation
type CommandConfig struct {
	CfgFile   string
	LogFormat string
	LogLevel  string
}

// NewRootCommand creates a new root command with isolated state
func NewRootCommand() *cobra.Command {
	config := &CommandConfig{}

	rootCmd := &cobra.Command{
		Use:   "config-sidecar",
		Short: "Fetch config, apply template, and output config files.",
		Long:  "config-sidecar is a CLI tool to fetch configuration, apply templates, and output config files. Use the 'template' subcommand to render templates.",
	}

	// Add persistent flags with isolated state
	rootCmd.PersistentFlags().StringVar(&config.CfgFile, "config", "", "Path to config file (yaml/toml/json)")
	rootCmd.PersistentFlags().StringVar(&config.LogFormat, "log-format", "pretty", "Log format: pretty or json (default: pretty)")
	rootCmd.PersistentFlags().StringVar(&config.LogLevel, "log-level", "info", "Log level: debug, info, error, fatal (default: info)")

	// Bind flags (note: viper binding is optional and can cause issues in tests)
	viper.BindPFlag("config", rootCmd.PersistentFlags().Lookup("config"))
	viper.BindPFlag("log-format", rootCmd.PersistentFlags().Lookup("log-format"))
	viper.BindPFlag("log-level", rootCmd.PersistentFlags().Lookup("log-level"))

	// Add subcommands
	rootCmd.AddCommand(NewTemplateCommand(config))
	rootCmd.AddCommand(NewExportSchemaCommand())

	return rootCmd
}

// Execute creates and executes the root command (for main.go)
func Execute() {
	rootCmd := NewRootCommand()
	if err := rootCmd.Execute(); err != nil {
		panic(err)
	}
}

// Legacy global variable for backwards compatibility (deprecated)
var RootCmd = NewRootCommand()
