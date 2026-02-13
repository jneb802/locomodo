package commands

import (
	"fmt"

	"github.com/benjmarston/locomodo/internal/config"
	"github.com/benjmarston/locomodo/internal/detect"
	"github.com/benjmarston/locomodo/internal/ollama"
	"github.com/benjmarston/locomodo/internal/output"
	"github.com/spf13/cobra"
)

var serverStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Health check all configured endpoints",
	RunE:  runServerStatus,
}

func init() {
	serverCmd.AddCommand(serverStatusCmd)
}

func runServerStatus(cmd *cobra.Command, args []string) error {
	cfgPath, err := config.FindConfigFile(cfgFile)
	if err != nil {
		return err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}

	lanIP, _ := detect.LANIP()

	output.Header("Endpoint Status")

	rows := [][]string{{"Name", "Port", "Localhost", "LAN"}}
	allOK := true

	for _, ep := range cfg.Endpoints {
		localResult := ollama.CheckHealth("127.0.0.1", ep.Port)
		localStatus := statusIcon(localResult.Status)

		lanStatus := "n/a"
		if lanIP != "" {
			lanResult := ollama.CheckHealth(lanIP, ep.Port)
			lanStatus = statusIcon(lanResult.Status)
			if lanResult.Status != ollama.HealthOK {
				allOK = false
			}
		}

		if localResult.Status != ollama.HealthOK {
			allOK = false
		}

		rows = append(rows, []string{
			ep.Name,
			fmt.Sprintf("%d", ep.Port),
			localStatus,
			lanStatus,
		})
	}

	output.Table(rows)

	if !allOK {
		fmt.Println()
		output.Warn("Some endpoints are not healthy. Run 'locomodo server start' to launch them.")
	}

	return nil
}

func statusIcon(s ollama.HealthStatus) string {
	switch s {
	case ollama.HealthOK:
		return "OK"
	default:
		return "FAIL (" + s.String() + ")"
	}
}
