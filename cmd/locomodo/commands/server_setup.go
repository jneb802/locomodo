package commands

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"

	"github.com/benjmarston/locomodo/internal/config"
	"github.com/benjmarston/locomodo/internal/detect"
	"github.com/benjmarston/locomodo/internal/output"
	"github.com/benjmarston/locomodo/internal/portutil"
	"github.com/spf13/cobra"
)

var serverSetupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Preflight checks and pull missing models",
	RunE:  runServerSetup,
}

func init() {
	serverCmd.AddCommand(serverSetupCmd)
}

func runServerSetup(cmd *cobra.Command, args []string) error {
	// Load config
	cfgPath, err := config.FindConfigFile(cfgFile)
	if err != nil {
		return err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}
	slog.Debug("loaded config", "path", cfgPath, "endpoints", len(cfg.Endpoints))

	// --- Preflight checks ---
	output.Header("Preflight Checks")

	// Ollama binary
	info, err := detect.Ollama()
	if err != nil {
		output.Fail("ollama: %s", err)
		return fmt.Errorf("ollama not found")
	}
	output.OK("ollama %s at %s", info.Version, info.Path)

	// GPUs
	gpus := detect.GPUs()
	if len(gpus) > 0 {
		for _, g := range gpus {
			output.OK("GPU %d: %s (%d MB)", g.Index, g.Name, g.MemoryMB)
		}
	} else {
		output.Warn("No NVIDIA GPUs detected (CPU mode or macOS Metal)")
	}

	// LAN IP
	lanIP, err := detect.LANIP()
	if err != nil {
		output.Warn("Could not detect LAN IP: %s", err)
	} else {
		output.OK("LAN IP: %s", lanIP)
	}

	// Port conflicts
	output.Header("Port Availability")
	portsOK := true
	for _, ep := range cfg.Endpoints {
		if portutil.IsInUse("127.0.0.1", ep.Port) {
			output.Fail("Port %d (%s) is already in use — stop the conflicting service or choose a different port", ep.Port, ep.Name)
			portsOK = false
		} else {
			output.OK("Port %d (%s) is available", ep.Port, ep.Name)
		}
	}
	if !portsOK {
		output.Warn("Some ports are in use. Fix conflicts before running 'server start'.")
	}

	// --- Pull models ---
	output.Header("Models")
	for _, ep := range cfg.Endpoints {
		slog.Info("pulling model", "model", ep.Model, "endpoint", ep.Name)
		output.Bullet("Pulling %s for endpoint %q ...", ep.Model, ep.Name)

		pullCmd := exec.Command(info.Path, "pull", ep.Model)
		pullCmd.Stdout = os.Stdout
		pullCmd.Stderr = os.Stderr
		if cfg.ModelDir != "" {
			pullCmd.Env = append(os.Environ(), "OLLAMA_MODELS="+cfg.ModelDir)
		}

		if err := pullCmd.Run(); err != nil {
			output.Fail("Failed to pull %s: %s", ep.Model, err)
			return fmt.Errorf("model pull failed for %s", ep.Model)
		}
		output.OK("Model %s ready", ep.Model)
	}

	fmt.Println()
	output.OK("Setup complete. Run 'locomodo server start' to launch endpoints.")
	return nil
}
