//go:build !windows

// Package services provides a no-op console window helper on non-Windows platforms.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import "os/exec"

func hideWorkerConsoleWindow(_ *exec.Cmd) {}
