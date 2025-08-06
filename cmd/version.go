package cmd

import (
	"runtime"

	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version of config-sidecar CLI.",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Printf("config-sidecar CLI version: %s\nGo version: %s\n", cliVersion, runtime.Version())
	},
}
