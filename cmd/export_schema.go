
package cmd

import (
	"os"
	"github.com/spf13/cobra"
)

func NewExportSchemaCommand() *cobra.Command {
	var exportSchemaOutput string
	cmd := &cobra.Command{
		Use:   "export-schema",
		Short: "Export the embedded config JSON schema to a file.",
		Run: func(cmd *cobra.Command, args []string) {
			if exportSchemaOutput == "" {
				cmd.PrintErrln("--output flag is required")
				os.Exit(1)
			}
			err := os.WriteFile(exportSchemaOutput, embeddedSchema, 0644)
			if err != nil {
				cmd.PrintErrf("Failed to write schema: %v\n", err)
				os.Exit(1)
			}
			cmd.Printf("Config JSON schema exported to %s\n", exportSchemaOutput)
		},
	}
	cmd.Flags().StringVar(&exportSchemaOutput, "output", "", "Path to output the JSON schema file (required)")
	cmd.MarkFlagRequired("output")
	return cmd
}
