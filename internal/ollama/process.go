package ollama

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"sync"
)

// Process represents a single ollama serve child process.
type Process struct {
	Name     string
	Port     int
	GPU      int
	ModelDir string
	BindAddr string
	OllamaPath string

	cmd  *exec.Cmd
	mu   sync.Mutex
	done chan struct{}
}

func NewProcess(name string, port, gpu int, modelDir, bindAddr, ollamaPath string) *Process {
	return &Process{
		Name:       name,
		Port:       port,
		GPU:        gpu,
		ModelDir:   modelDir,
		BindAddr:   bindAddr,
		OllamaPath: ollamaPath,
		done:       make(chan struct{}),
	}
}

func (p *Process) Start() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	host := fmt.Sprintf("%s:%d", p.BindAddr, p.Port)

	p.cmd = exec.Command(p.OllamaPath, "serve")
	p.cmd.Env = append(os.Environ(),
		"OLLAMA_HOST="+host,
	)

	if p.GPU >= 0 {
		p.cmd.Env = append(p.cmd.Env,
			"CUDA_VISIBLE_DEVICES="+strconv.Itoa(p.GPU),
		)
	}

	if p.ModelDir != "" {
		p.cmd.Env = append(p.cmd.Env,
			"OLLAMA_MODELS="+p.ModelDir,
		)
	}

	setProcAttr(p.cmd)

	p.cmd.Stdout = os.Stdout
	p.cmd.Stderr = os.Stderr

	slog.Info("starting ollama serve", "endpoint", p.Name, "host", host, "gpu", p.GPU)

	if err := p.cmd.Start(); err != nil {
		return fmt.Errorf("starting ollama for %s: %w", p.Name, err)
	}

	go func() {
		defer close(p.done)
		if err := p.cmd.Wait(); err != nil {
			slog.Debug("ollama process exited", "endpoint", p.Name, "err", err)
		}
	}()

	return nil
}

func (p *Process) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cmd == nil || p.cmd.Process == nil {
		return nil
	}

	slog.Info("stopping ollama serve", "endpoint", p.Name)
	return killProcess(p.cmd)
}

// Wait blocks until the process exits.
func (p *Process) Wait() {
	<-p.done
}

// Running returns true if the process hasn't exited yet.
func (p *Process) Running() bool {
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}
