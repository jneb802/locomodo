//go:build !windows

package ollama

import (
	"os/exec"
	"syscall"
)

func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}

func killProcess(cmd *exec.Cmd) error {
	// Kill the entire process group
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
}
