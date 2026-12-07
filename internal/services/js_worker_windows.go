//go:build windows

// Package services hides console windows when spawning the persistent Node.js VM worker on Windows.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"os/exec"
	"syscall"
)

func hideWorkerConsoleWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
