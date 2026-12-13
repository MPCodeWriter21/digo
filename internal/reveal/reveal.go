// Package reveal opens the system file manager with a chosen path.
package reveal

import (
	"fmt"
	"os/exec"
	pathpkg "path"
	"runtime"
)

type command struct {
	name string
	args []string
}

// Show reveals path in the desktop file manager.
func Show(path string) error {
	name, args, ok := Command(runtime.GOOS, path)
	if !ok {
		return fmt.Errorf("showing files is not supported on %s", runtime.GOOS)
	}
	if err := exec.Command(name, args...).Start(); err != nil {
		return fmt.Errorf("open file manager: %w", err)
	}
	return nil
}

// Command returns the OS command that reveals path in the file manager.
func Command(goos, path string) (string, []string, bool) {
	cmd, ok := showCommand(goos, path)
	if !ok {
		return "", nil, false
	}
	return cmd.name, cmd.args, true
}

func showCommand(goos, path string) (command, bool) {
	switch goos {
	case "windows":
		return command{name: "explorer.exe", args: []string{"/select," + path}}, true
	case "darwin":
		return command{name: "open", args: []string{"-R", path}}, true
	default:
		return command{name: "xdg-open", args: []string{pathpkg.Dir(path)}}, true
	}
}
