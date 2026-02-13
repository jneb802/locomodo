package commands

import (
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Manage Ollama server endpoints",
}

func init() {
	rootCmd.AddCommand(serverCmd)
}
