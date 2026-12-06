//go:build windows

package service

import (
	"fmt"
	"os"
	"os/exec"
)

// Install registers a logon-triggered scheduled task that runs the sync agent.
func Install() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate executable: %w", err)
	}

	command := `"` + exe + `" sync --watch`
	err = exec.Command("schtasks", "/Create", "/SC", "ONLOGON", "/TN", taskName, "/TR", command, "/F").Run()
	if err != nil {
		return fmt.Errorf("create scheduled task: %w", err)
	}
	_ = exec.Command("schtasks", "/Run", "/TN", taskName).Run()
	return nil
}

// Uninstall stops and removes the sync agent scheduled task.
func Uninstall() error {
	_ = exec.Command("schtasks", "/End", "/TN", taskName).Run()
	if err := exec.Command("schtasks", "/Delete", "/TN", taskName, "/F").Run(); err != nil {
		return fmt.Errorf("delete scheduled task: %w", err)
	}
	return nil
}
