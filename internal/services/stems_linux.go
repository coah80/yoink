//go:build linux

package services

import (
	"os/exec"
	"syscall"
)

func setStemsProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
}
