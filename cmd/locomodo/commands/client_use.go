package commands

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/benjmarston/locomodo/internal/claudeenv"
	"github.com/benjmarston/locomodo/internal/config"
	"github.com/benjmarston/locomodo/internal/detect"
	"github.com/spf13/cobra"
)

var useHost string

var clientUseCmd = &cobra.Command{
	Use:   "use <endpoint>",
	Short: "Launch Claude Code connected to a locomodo endpoint",
	Args:  cobra.ExactArgs(1),
	RunE:  runClientUse,
}

func init() {
	clientUseCmd.Flags().StringVar(&useHost, "host", "", "server host (default: auto-detect LAN IP)")
	clientCmd.AddCommand(clientUseCmd)
}

func runClientUse(cmd *cobra.Command, args []string) error {
	cfgPath, err := config.FindConfigFile(cfgFile)
	if err != nil {
		return err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}

	ep, err := findEndpoint(cfg, args[0])
	if err != nil {
		return err
	}

	claudeInfo, err := detect.Claude()
	if err != nil {
		return fmt.Errorf("claude CLI not found in PATH: %w", err)
	}

	host := useHost
	if host == "" {
		lanIP, err := detect.LANIP()
		if err != nil {
			return fmt.Errorf("could not detect LAN IP (use --host to specify): %w", err)
		}
		host = lanIP
	}

	vars := claudeenv.ForEndpoint(*ep, host)

	// Build environment with locomodo vars injected
	env := os.Environ()
	for k, v := range vars.AsMap() {
		env = append(env, k+"="+v)
	}

	// Launch claude, replacing the current process
	claudeCmd := exec.Command(claudeInfo.Path, "--model", vars.Model)
	claudeCmd.Env = env
	claudeCmd.Stdin = os.Stdin
	claudeCmd.Stdout = os.Stdout
	claudeCmd.Stderr = os.Stderr

	return claudeCmd.Run()
}
