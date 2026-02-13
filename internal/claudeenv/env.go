package claudeenv

import (
	"fmt"

	"github.com/benjmarston/locomodo/internal/config"
)

type EnvVars struct {
	BaseURL  string
	AuthToken string
	APIKey   string
	Model    string
}

// ForEndpoint builds the ANTHROPIC_* env vars for a given endpoint.
func ForEndpoint(ep config.Endpoint, host string) EnvVars {
	return EnvVars{
		BaseURL:   fmt.Sprintf("http://%s:%d/v1", host, ep.Port),
		AuthToken: "ollama",
		APIKey:    "ollama",
		Model:     ep.Model,
	}
}

// AsMap returns the env vars as a string map.
func (e EnvVars) AsMap() map[string]string {
	return map[string]string{
		"ANTHROPIC_BASE_URL":   e.BaseURL,
		"ANTHROPIC_AUTH_TOKEN": e.AuthToken,
		"ANTHROPIC_API_KEY":    e.APIKey,
	}
}
