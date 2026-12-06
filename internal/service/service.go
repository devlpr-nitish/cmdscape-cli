// Package service manages the background sync agent that keeps draining the
// local command queue when the user is online. Each supported operating system
// implements Install and Uninstall using its native supervisor.
package service

import (
	"os"
	"path/filepath"

	"github.com/devlpr-nitish/cmdscape-cli/internal/config"
)

const (
	label    = "com.cmdscape.sync"
	taskName = "CmdscapeSync"
	unitName = "cmdscape-sync"
)

func logPath() string {
	dir, err := config.Dir()
	if err != nil {
		return filepath.Join(os.TempDir(), "cmdscape-sync.log")
	}
	_ = os.MkdirAll(dir, 0o700)
	return filepath.Join(dir, "sync.log")
}
