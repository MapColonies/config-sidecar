package main

import (
	"example.com/config-sidecar/cmd"
)

func main() {
	rootCmd := cmd.NewRootCommand()
	if err := rootCmd.Execute(); err != nil {
		panic(err)
	}
}
