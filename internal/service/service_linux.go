//go:build linux

package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func unitPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "systemd", "user", unitName+".service"), nil
}

func unitContent(exe, log string) string {
	return strings.Join([]string{
		"[Unit]",
		"Description=Cmdscape command sync",
		"After=network-online.target",
		"Wants=network-online.target",
		"",
		"[Service]",
		"ExecStart=" + exe + " sync --watch",
		"Restart=on-failure",
		"RestartSec=30",
		"StandardOutput=append:" + log,
		"StandardError=append:" + log,
		"",
		"[Install]",
		"WantedBy=default.target",
		"",
	}, "\n")
}

// Install registers the sync agent as a systemd user service and starts it.
func Install() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate executable: %w", err)
	}

	path, err := unitPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create systemd user dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(unitContent(exe, logPath())), 0o644); err != nil {
		return fmt.Errorf("write systemd unit: %w", err)
	}

	if err := exec.Command("systemctl", "--user", "daemon-reload").Run(); err != nil {
		return fmt.Errorf("reload systemd user daemon: %w", err)
	}
	if err := exec.Command("systemctl", "--user", "enable", "--now", unitName+".service").Run(); err != nil {
		return fmt.Errorf("enable systemd user service: %w", err)
	}
	return nil
}

// Uninstall stops and removes the sync agent service.
func Uninstall() error {
	path, err := unitPath()
	if err != nil {
		return err
	}

	_ = exec.Command("systemctl", "--user", "disable", "--now", unitName+".service").Run()

	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove systemd unit: %w", err)
	}
	_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
	return nil
}
