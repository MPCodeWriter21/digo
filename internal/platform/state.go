package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// UserStateDir returns the OS user-state directory for app. State data such as
// undo journals lives here instead of the config directory.
func UserStateDir(app string) (string, error) {
	base, err := stateBase()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, app), nil
}

func stateBase() (string, error) {
	if runtime.GOOS != "windows" {
		if dir := strings.TrimSpace(os.Getenv("XDG_STATE_HOME")); dir != "" && filepath.IsAbs(dir) {
			return dir, nil
		}
	}
	if runtime.GOOS == "windows" {
		if dir := strings.TrimSpace(os.Getenv("LocalAppData")); dir != "" {
			return dir, nil
		}
		return os.UserConfigDir()
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "darwin" {
		return filepath.Join(home, "Library", "Application Support"), nil
	}
	return filepath.Join(home, ".local", "state"), nil
}
