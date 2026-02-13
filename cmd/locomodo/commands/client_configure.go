package commands

import (
	"fmt"

	"github.com/benjmarston/locomodo/internal/claudeenv"
	"github.com/benjmarston/locomodo/internal/config"
	"github.com/benjmarston/locomodo/internal/detect"
	"github.com/benjmarston/locomodo/internal/output"
	"github.com/spf13/cobra"
)

var (
	configureEndpoint string
	configureFormat   string
	configureHost     string
)

var clientConfigureCmd = &cobra.Command{
	Use:   "configure",
	Short: "Print env var export commands for Claude Code",
	Long: `Print the environment variable export commands needed to point Claude Code
at a locomodo endpoint. Copy-paste the output or eval it in your shell.

Examples:
  eval $(locomodo client configure --endpoint coding)
  locomodo client configure --endpoint coding --format dotenv > .env`,
	RunE: runClientConfigure,
}

func init() {
	clientConfigureCmd.Flags().StringVar(&configureEndpoint, "endpoint", "", "endpoint name (uses first if omitted)")
	clientConfigureCmd.Flags().StringVar(&configureFormat, "format", "bash", "output format: bash, powershell, dotenv")
	clientConfigureCmd.Flags().StringVar(&configureHost, "host", "", "server host (default: auto-detect LAN IP)")
	clientCmd.AddCommand(clientConfigureCmd)
}

func runClientConfigure(cmd *cobra.Command, args []string) error {
	cfgPath, err := config.FindConfigFile(cfgFile)
	if err != nil {
		return err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}

	ep, err := findEndpoint(cfg, configureEndpoint)
	if err != nil {
		return err
	}

	host := configureHost
	if host == "" {
		lanIP, err := detect.LANIP()
		if err != nil {
			return fmt.Errorf("could not detect LAN IP (use --host to specify): %w", err)
		}
		host = lanIP
	}

	format := claudeenv.ShellFormat(configureFormat)
	vars := claudeenv.ForEndpoint(*ep, host)

	output.Header(fmt.Sprintf("Environment for endpoint %q", ep.Name))
	fmt.Print(claudeenv.Export(vars, format))

	if format == claudeenv.FormatBash {
		fmt.Printf("\n# Tip: eval $(locomodo client configure --endpoint %s)\n", ep.Name)
	}

	return nil
}

func findEndpoint(cfg *config.Config, name string) (*config.Endpoint, error) {
	if name == "" {
		return &cfg.Endpoints[0], nil
	}
	for i := range cfg.Endpoints {
		if cfg.Endpoints[i].Name == name {
			return &cfg.Endpoints[i], nil
		}
	}
	var names []string
	for _, ep := range cfg.Endpoints {
		names = append(names, ep.Name)
	}
	return nil, fmt.Errorf("endpoint %q not found (available: %v)", name, names)
}
