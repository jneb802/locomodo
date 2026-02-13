package detect

import (
	"os/exec"
	"strconv"
	"strings"
)

type GPUInfo struct {
	Index      int
	Name       string
	MemoryMB   int
}

// GPUs detects NVIDIA GPUs via nvidia-smi. Returns nil (no error) on
// systems without NVIDIA GPUs (e.g. macOS, AMD-only).
func GPUs() []GPUInfo {
	out, err := exec.Command(
		"nvidia-smi",
		"--query-gpu=index,name,memory.total",
		"--format=csv,noheader,nounits",
	).Output()
	if err != nil {
		return nil
	}

	var gpus []GPUInfo
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		parts := strings.SplitN(line, ", ", 3)
		if len(parts) < 3 {
			continue
		}
		idx, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
		mem, _ := strconv.Atoi(strings.TrimSpace(parts[2]))
		gpus = append(gpus, GPUInfo{
			Index:    idx,
			Name:     strings.TrimSpace(parts[1]),
			MemoryMB: mem,
		})
	}
	return gpus
}
