package ollama

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/benjmarston/locomodo/internal/config"
)

// Manager orchestrates multiple ollama serve processes.
type Manager struct {
	cfg        *config.Config
	ollamaPath string
	processes  []*Process
}

func NewManager(cfg *config.Config, ollamaPath string) *Manager {
	return &Manager{
		cfg:        cfg,
		ollamaPath: ollamaPath,
	}
}

// StartAll starts an ollama serve process for each configured endpoint.
func (m *Manager) StartAll() error {
	for _, ep := range m.cfg.Endpoints {
		p := NewProcess(ep.Name, ep.Port, ep.GPU, m.cfg.ModelDir, m.cfg.BindAddress, m.ollamaPath)
		if err := p.Start(); err != nil {
			// Stop any already-started processes
			m.StopAll()
			return err
		}
		m.processes = append(m.processes, p)
	}
	return nil
}

// StopAll sends SIGTERM to all running processes and waits for them to exit.
func (m *Manager) StopAll() {
	for _, p := range m.processes {
		if p.Running() {
			if err := p.Stop(); err != nil {
				slog.Warn("error stopping process", "endpoint", p.Name, "err", err)
			}
		}
	}
	// Wait for all to exit
	for _, p := range m.processes {
		p.Wait()
	}
}

// WaitForHealthy waits until all endpoints respond to health checks or timeout.
func (m *Manager) WaitForHealthy(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	healthy := make(map[string]bool)

	for time.Now().Before(deadline) {
		allHealthy := true
		for _, ep := range m.cfg.Endpoints {
			if healthy[ep.Name] {
				continue
			}
			c := NewClient("127.0.0.1", ep.Port)
			if c.IsHealthy() {
				healthy[ep.Name] = true
				slog.Info("endpoint healthy", "name", ep.Name, "port", ep.Port)
			} else {
				allHealthy = false
			}
		}
		if allHealthy {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	var unhealthy []string
	for _, ep := range m.cfg.Endpoints {
		if !healthy[ep.Name] {
			unhealthy = append(unhealthy, fmt.Sprintf("%s (port %d)", ep.Name, ep.Port))
		}
	}
	return fmt.Errorf("endpoints not healthy after %s: %v", timeout, unhealthy)
}

// Processes returns the managed processes.
func (m *Manager) Processes() []*Process {
	return m.processes
}
