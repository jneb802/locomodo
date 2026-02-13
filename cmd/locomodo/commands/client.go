package commands

import (
	"github.com/spf13/cobra"
)

var clientCmd = &cobra.Command{
	Use:   "client",
	Short: "Configure and test Claude Code client connections",
}

func init() {
	rootCmd.AddCommand(clientCmd)
}
