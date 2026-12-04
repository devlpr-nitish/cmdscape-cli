package shell

import (
	"os"
	"path/filepath"
)

func ShellType() string {
	shell := filepath.Base(os.Getenv("SHELL"))
	if shell == "" || shell == "." || shell == string(filepath.Separator) {
		return "unknown"
	}
	return shell
}

func DeviceName() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "cli"
	}
	return name
}
