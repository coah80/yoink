//go:build !linux

package services

import "os/exec"

func setStemsProcAttr(*exec.Cmd) {}
