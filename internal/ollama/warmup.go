package ollama

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type generateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// Warmup sends a short prompt to the model to load it into memory.
func Warmup(host string, port int, model string) error {
	url := fmt.Sprintf("http://%s:%d/api/generate", host, port)

	body, _ := json.Marshal(generateRequest{
		Model:  model,
		Prompt: "hi",
		Stream: false,
	})

	slog.Info("warming up model", "model", model, "port", port)

	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("warmup %s: %w", model, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("warmup %s: HTTP %d", model, resp.StatusCode)
	}

	slog.Info("warmup complete", "model", model)
	return nil
}
