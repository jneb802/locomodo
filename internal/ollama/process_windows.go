//go:build windows

package ollama

import (
	"os/exec"
	"syscall"
)

func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
}

func killProcess(cmd *exec.Cmd) error {
	// On Windows, send Ctrl+Break to the process group, then kill if needed.
	// cmd.Process.Kill() sends TerminateProcess which is the Windows equivalent.
	return cmd.Process.Kill()
}
