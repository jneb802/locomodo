package commands

import (
	"fmt"

	"github.com/benjmarston/locomodo/internal/config"
	"github.com/benjmarston/locomodo/internal/detect"
	"github.com/benjmarston/locomodo/internal/ollama"
	"github.com/benjmarston/locomodo/internal/output"
	"github.com/spf13/cobra"
)

var testHost string

var clientTestCmd = &cobra.Command{
	Use:   "test",
	Short: "Probe all server endpoints from the client side",
	RunE:  runClientTest,
}

func init() {
	clientTestCmd.Flags().StringVar(&testHost, "host", "", "server host (default: auto-detect LAN IP)")
	clientCmd.AddCommand(clientTestCmd)
}

func runClientTest(cmd *cobra.Command, args []string) error {
	cfgPath, err := config.FindConfigFile(cfgFile)
	if err != nil {
		return err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}

	host := testHost
	if host == "" {
		lanIP, err := detect.LANIP()
		if err != nil {
			return fmt.Errorf("could not detect LAN IP (use --host to specify): %w", err)
		}
		host = lanIP
	}

	output.Header("Probing Endpoints")
	allOK := true

	for _, ep := range cfg.Endpoints {
		result := ollama.CheckHealth(host, ep.Port)

		switch result.Status {
		case ollama.HealthOK:
			output.OK("%s (port %d): healthy (%s)", ep.Name, ep.Port, result.Latency.Round(1e6))

			// Also check if the model is available
			c := ollama.NewClient(host, ep.Port)
			has, err := c.HasModel(ep.Model)
			if err != nil {
				output.Warn("  Could not check model %s: %s", ep.Model, err)
			} else if has {
				output.OK("  Model %s is available", ep.Model)
			} else {
				output.Warn("  Model %s not found — run 'locomodo server setup' to pull it", ep.Model)
			}
		default:
			output.Fail("%s (port %d): %s — %s", ep.Name, ep.Port, result.Status, result.Detail)
			allOK = false
		}
	}

	if !allOK {
		return fmt.Errorf("some endpoints are not reachable")
	}

	fmt.Println()
	output.OK("All endpoints healthy and reachable from %s", host)
	return nil
}
