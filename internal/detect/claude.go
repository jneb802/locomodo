package detect

import (
	"os/exec"
)

type ClaudeInfo struct {
	Path string
}

// Claude checks whether the claude CLI is available in PATH.
func Claude() (*ClaudeInfo, error) {
	path, err := exec.LookPath("claude")
	if err != nil {
		return nil, err
	}
	return &ClaudeInfo{Path: path}, nil
}
