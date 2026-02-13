package detect

import (
	"fmt"
	"os/exec"
	"strings"
)

type OllamaInfo struct {
	Path    string
	Version string
}

func Ollama() (*OllamaInfo, error) {
	path, err := exec.LookPath("ollama")
	if err != nil {
		return nil, fmt.Errorf("ollama not found in PATH — install from https://ollama.com")
	}

	out, err := exec.Command(path, "--version").CombinedOutput()
	if err != nil {
		return &OllamaInfo{Path: path, Version: "unknown"}, nil
	}

	version := strings.TrimSpace(string(out))
	// ollama prints "ollama version 0.x.y" — extract the version part
	if parts := strings.Fields(version); len(parts) >= 3 {
		version = parts[len(parts)-1]
	}

	return &OllamaInfo{Path: path, Version: version}, nil
}
