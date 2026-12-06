//go:build darwin

package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

func plistPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist"), nil
}

func plistContent(exe, log string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>` + label + `</string>
  <key>ProgramArguments</key>
  <array>
    <string>` + exe + `</string>
    <string>sync</string>
    <string>--watch</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>StandardOutPath</key>
  <string>` + log + `</string>
  <key>StandardErrorPath</key>
  <string>` + log + `</string>
</dict>
</plist>
`
}

// Install registers the sync agent with launchd and starts it.
func Install() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate executable: %w", err)
	}

	path, err := plistPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create LaunchAgents dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(plistContent(exe, logPath())), 0o644); err != nil {
		return fmt.Errorf("write launchd plist: %w", err)
	}

	uid := strconv.Itoa(os.Getuid())
	domain := "gui/" + uid

	_ = exec.Command("launchctl", "bootout", domain+"/"+label).Run()
	if err := exec.Command("launchctl", "bootstrap", domain, path).Run(); err != nil {
		_ = exec.Command("launchctl", "unload", path).Run()
		if err2 := exec.Command("launchctl", "load", "-w", path).Run(); err2 != nil {
			return fmt.Errorf("load launchd agent: %w", err)
		}
	}
	return nil
}

// Uninstall stops the sync agent and removes its launchd definition.
func Uninstall() error {
	path, err := plistPath()
	if err != nil {
		return err
	}

	uid := strconv.Itoa(os.Getuid())
	_ = exec.Command("launchctl", "bootout", "gui/"+uid+"/"+label).Run()
	_ = exec.Command("launchctl", "unload", "-w", path).Run()

	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove launchd plist: %w", err)
	}
	return nil
}
