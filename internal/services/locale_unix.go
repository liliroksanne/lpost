//go:build !windows

// Package services provides POSIX locale detection fallback for Linux and macOS hosts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"os"
	"strings"
)

// detectNativeOSLocale inspects LANGUAGE on Unix hosts when LC_ALL and LANG are unset.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func detectNativeOSLocale() string {
	if raw := strings.TrimSpace(os.Getenv("LANGUAGE")); raw != "" {
		first := strings.Split(raw, ":")[0]
		if first != "" {
			return first
		}
	}
	return ""
}
