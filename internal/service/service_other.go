//go:build !darwin && !linux && !windows

package service

import "fmt"

// Install is unsupported on this platform; the caller falls back to the
// shell-hook + on-record full drain behaviour.
func Install() error {
	return fmt.Errorf("background sync agent is not supported on this platform")
}

// Uninstall is a no-op on unsupported platforms.
func Uninstall() error {
	return nil
}
