package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Endpoint struct {
	Name  string `toml:"name"`
	Model string `toml:"model"`
	GPU   int    `toml:"gpu"`
	Port  int    `toml:"port"`
}

type Config struct {
	ModelDir    string     `toml:"model_dir"`
	BindAddress string     `toml:"bind_address"`
	Endpoints   []Endpoint `toml:"endpoint"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	cfg.applyDefaults()

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.BindAddress == "" {
		c.BindAddress = "0.0.0.0"
	}
	for i := range c.Endpoints {
		if c.Endpoints[i].Port == 0 {
			c.Endpoints[i].Port = 11434 + i
		}
	}
}

func (c *Config) Validate() error {
	if len(c.Endpoints) == 0 {
		return fmt.Errorf("config: at least one [[endpoint]] is required")
	}

	names := make(map[string]bool)
	ports := make(map[int]bool)

	for i, ep := range c.Endpoints {
		if ep.Name == "" {
			return fmt.Errorf("config: endpoint[%d] missing name", i)
		}
		if ep.Model == "" {
			return fmt.Errorf("config: endpoint %q missing model", ep.Name)
		}
		if ep.Port < 1 || ep.Port > 65535 {
			return fmt.Errorf("config: endpoint %q has invalid port %d", ep.Name, ep.Port)
		}
		if names[ep.Name] {
			return fmt.Errorf("config: duplicate endpoint name %q", ep.Name)
		}
		if ports[ep.Port] {
			return fmt.Errorf("config: duplicate port %d", ep.Port)
		}
		names[ep.Name] = true
		ports[ep.Port] = true
	}

	if c.ModelDir != "" {
		abs, err := filepath.Abs(c.ModelDir)
		if err != nil {
			return fmt.Errorf("config: invalid model_dir: %w", err)
		}
		c.ModelDir = abs
	}

	return nil
}

func FindConfigFile(explicit string) (string, error) {
	if explicit != "" {
		if _, err := os.Stat(explicit); err != nil {
			return "", fmt.Errorf("config file not found: %s", explicit)
		}
		return explicit, nil
	}

	candidates := []string{
		"locomodo.toml",
	}

	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates,
			filepath.Join(home, ".config", "locomodo", "locomodo.toml"),
			filepath.Join(home, ".locomodo.toml"),
		)
	}

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}

	return "", fmt.Errorf("no config file found; create locomodo.toml or use --config")
}
