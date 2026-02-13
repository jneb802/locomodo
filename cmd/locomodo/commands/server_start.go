package commands

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/benjmarston/locomodo/internal/config"
	"github.com/benjmarston/locomodo/internal/detect"
	"github.com/benjmarston/locomodo/internal/ollama"
	"github.com/benjmarston/locomodo/internal/output"
	"github.com/benjmarston/locomodo/internal/portutil"
	"github.com/spf13/cobra"
)

var warmFlag bool

var serverStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start Ollama serve processes for all endpoints",
	RunE:  runServerStart,
}

func init() {
	serverStartCmd.Flags().BoolVar(&warmFlag, "warm", false, "warm up models after starting")
	serverCmd.AddCommand(serverStartCmd)
}

func runServerStart(cmd *cobra.Command, args []string) error {
	cfgPath, err := config.FindConfigFile(cfgFile)
	if err != nil {
		return err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}

	info, err := detect.Ollama()
	if err != nil {
		return fmt.Errorf("ollama not found: %w", err)
	}

	// Check for port conflicts
	for _, ep := range cfg.Endpoints {
		if portutil.IsInUse("127.0.0.1", ep.Port) {
			return fmt.Errorf("port %d (%s) is already in use — stop the conflicting service or choose a different port", ep.Port, ep.Name)
		}
	}

	mgr := ollama.NewManager(cfg, info.Path)

	output.Header("Starting Endpoints")
	if err := mgr.StartAll(); err != nil {
		return err
	}

	// Wait for all to become healthy
	output.Bullet("Waiting for endpoints to become healthy...")
	if err := mgr.WaitForHealthy(30 * time.Second); err != nil {
		output.Warn("%s", err)
	} else {
		output.OK("All endpoints healthy")
	}

	// Print endpoint table
	lanIP, _ := detect.LANIP()
	output.Header("Endpoints")
	rows := [][]string{{"Name", "Model", "Port", "LAN URL"}}
	for _, ep := range cfg.Endpoints {
		lanURL := fmt.Sprintf("http://%s:%d", lanIP, ep.Port)
		if lanIP == "" {
			lanURL = "n/a"
		}
		rows = append(rows, []string{ep.Name, ep.Model, fmt.Sprintf("%d", ep.Port), lanURL})
	}
	output.Table(rows)

	// Optional warmup
	if warmFlag {
		output.Header("Warming Up Models")
		for _, ep := range cfg.Endpoints {
			if err := ollama.Warmup("127.0.0.1", ep.Port, ep.Model); err != nil {
				output.Warn("Warmup failed for %s: %s", ep.Name, err)
			} else {
				output.OK("Warmed up %s", ep.Name)
			}
		}
	}

	fmt.Println()
	slog.Info("all endpoints running — press Ctrl+C to stop")

	// Block until signal
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	fmt.Println()
	output.Header("Shutting Down")
	mgr.StopAll()
	output.OK("All endpoints stopped")
	return nil
}
