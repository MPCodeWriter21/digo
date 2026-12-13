// Package open hands a path to the desktop's default application and resolves
// the editor and shell commands used by the TUI and the CLI.
package open

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Command returns the OS command that opens path.
func Command(goos, path string) (string, []string, bool) {
	switch goos {
	case "windows":
		return "cmd", []string{"/c", "start", "", path}, true
	case "darwin":
		return "open", []string{path}, true
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly", "solaris":
		return "xdg-open", []string{path}, true
	default:
		return "", nil, false
	}
}

// Open starts the default application for path.
func Open(path string) error {
	name, args, ok := Command(runtime.GOOS, path)
	if !ok {
		return fmt.Errorf("opening files is not supported on %s", runtime.GOOS)
	}
	if err := exec.Command(name, args...).Start(); err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	return nil
}

// EditorCommand returns the editor selected by $VISUAL or $EDITOR, with the
// platform fallback used by the TUI.
func EditorCommand() (string, []string, bool) {
	for _, variable := range []string{"VISUAL", "EDITOR"} {
		fields := strings.Fields(os.Getenv(variable))
		if len(fields) > 0 {
			return fields[0], fields[1:], true
		}
	}
	if runtime.GOOS == "windows" {
		return "notepad", nil, true
	}
	if _, err := exec.LookPath("vi"); err == nil {
		return "vi", nil, true
	}
	return "", nil, false
}

// ShellCommand returns the user's shell.
func ShellCommand() (string, []string, bool) {
	if runtime.GOOS == "windows" {
		if value := strings.TrimSpace(os.Getenv("COMSPEC")); value != "" {
			return value, nil, true
		}
		if path, err := exec.LookPath("cmd.exe"); err == nil {
			return path, nil, true
		}
		return "cmd.exe", nil, true
	}
	if value := strings.TrimSpace(os.Getenv("SHELL")); value != "" {
		return value, nil, true
	}
	for _, name := range []string{"sh", "bash", "zsh"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil, true
		}
	}
	return "", nil, false
}

// Request describes one external command.
type Request struct {
	Name   string
	Args   []string
	Dir    string
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// Runner starts an external command. The CLI injects it in tests.
type Runner func(Request) error

// Exec runs request with the process environment.
func Exec(request Request) error {
	command := exec.Command(request.Name, request.Args...)
	command.Dir = request.Dir
	command.Stdin = request.Stdin
	command.Stdout = request.Stdout
	command.Stderr = request.Stderr
	return command.Run()
}
