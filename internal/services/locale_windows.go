//go:build windows

// Package services provides Windows native UI locale detection via kernel32.dll.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"syscall"
	"unsafe"
)

const localeNameMaxLength = 85

// detectNativeOSLocale queries Windows GetUserDefaultLocaleName without spawning a subprocess.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func detectNativeOSLocale() string {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GetUserDefaultLocaleName")
	buf := make([]uint16, localeNameMaxLength)
	ret, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if ret == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
