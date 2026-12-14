package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MPCodeWriter21/digo-tui/internal/config"
	"github.com/MPCodeWriter21/digo-tui/internal/open"
)

func runWithRunner(t *testing.T, runner open.Runner, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	program := NewProgram(strings.NewReader(""), &stdout, &stderr)
	program.SetRunner(runner)
	code := ExitOK
	if err := program.ExecuteContext(context.Background(), args); err != nil {
		code = program.reportError(err)
	}
	return code, stdout.String(), stderr.String()
}

func TestConfigCommands(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := config.Save(path, config.Defaults()); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runCLI(t, "-c", "config", "path", "--config", path, "--json")
	if code != ExitOK {
		t.Fatalf("path exit = %d (stderr %q)", code, stderr)
	}
	location := decodeData[configPathData](t, stdout)
	if location.WritePath != path || !location.Exists || !location.Explicit {
		t.Fatalf("location = %#v", location)
	}

	code, stdout, stderr = runCLI(t, "-c", "config", "show", "--config", path, "--json")
	if code != ExitOK {
		t.Fatalf("show exit = %d (stderr %q)", code, stderr)
	}
	shown := decodeData[configShowData](t, stdout)
	if !strings.Contains(shown.TOML, "[analysis]") {
		t.Fatalf("toml = %q", shown.TOML)
	}

	code, stdout, stderr = runCLI(t, "-c", "config", "get", "analysis.workers", "--config", path, "--json")
	if code != ExitOK {
		t.Fatalf("get exit = %d (stderr %q)", code, stderr)
	}
	if value := decodeData[configValueData](t, stdout); value.Value != float64(0) {
		t.Fatalf("workers = %#v", value.Value)
	}

	code, _, stderr = runCLI(t, "-c", "config", "set", "analysis.workers", "4", "--config", path, "--json")
	if code != ExitOK {
		t.Fatalf("set exit = %d (stderr %q)", code, stderr)
	}
	reloaded, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Analysis.Workers != 4 {
		t.Fatalf("workers = %d", reloaded.Analysis.Workers)
	}

	code, _, stderr = runCLI(t, "-c", "config", "set", "analysis.workers", "many", "--config", path)
	if code != ExitUsage || !strings.Contains(stderr, "integer") {
		t.Fatalf("invalid set exit = %d (stderr %q)", code, stderr)
	}

	code, _, stderr = runCLI(t, "-c", "config", "set", "ui.preview_width", "99", "--config", path)
	if code != ExitUsage || !strings.Contains(stderr, "invalid value") {
		t.Fatalf("out-of-range exit = %d (stderr %q)", code, stderr)
	}

	code, stdout, stderr = runCLI(t, "-c", "config", "validate", "--config", path, "--json")
	if code != ExitOK {
		t.Fatalf("validate exit = %d (stderr %q)", code, stderr)
	}
	var valid struct {
		Valid bool `json:"valid"`
	}
	valid.Valid = decodeData[struct {
		Valid bool `json:"valid"`
	}](t, stdout).Valid
	if !valid.Valid {
		t.Fatal("config reported invalid")
	}

	code, _, stderr = runCLI(t, "-c", "config", "get", "analysis.unknown", "--config", path)
	if code != ExitUsage || !strings.Contains(stderr, "unknown configuration key") {
		t.Fatalf("unknown key exit = %d (stderr %q)", code, stderr)
	}
}

func TestExternalCommandsUseTheRunner(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", "editor-under-test")
	t.Setenv("SHELL", "shell-under-test")
	t.Setenv("COMSPEC", "shell-under-test")

	captured := make([]open.Request, 0, 4)
	runner := func(request open.Request) error {
		captured = append(captured, request)
		return nil
	}

	code, _, stderr := runWithRunner(t, runner, "-c", "open", path)
	if code != ExitOK {
		t.Fatalf("open exit = %d (stderr %q)", code, stderr)
	}
	code, _, stderr = runWithRunner(t, runner, "-c", "reveal", path)
	if code != ExitOK {
		t.Fatalf("reveal exit = %d (stderr %q)", code, stderr)
	}
	code, _, stderr = runWithRunner(t, runner, "-c", "edit", path)
	if code != ExitOK {
		t.Fatalf("edit exit = %d (stderr %q)", code, stderr)
	}
	code, _, stderr = runWithRunner(t, runner, "-c", "shell", dir)
	if code != ExitOK {
		t.Fatalf("shell exit = %d (stderr %q)", code, stderr)
	}

	if len(captured) != 4 {
		t.Fatalf("captured = %d", len(captured))
	}
	if !containsArg(captured[0], path) {
		t.Fatalf("open request = %#v", captured[0])
	}
	if !containsArg(captured[1], path) && !containsArg(captured[1], filepath.Dir(path)) {
		t.Fatalf("reveal request = %#v", captured[1])
	}
	if captured[2].Name != "editor-under-test" || !containsArg(captured[2], path) {
		t.Fatalf("edit request = %#v", captured[2])
	}
	if captured[3].Name != "shell-under-test" || captured[3].Dir == "" {
		t.Fatalf("shell request = %#v", captured[3])
	}
}

func containsArg(request open.Request, value string) bool {
	if request.Dir == value {
		return true
	}
	for _, arg := range request.Args {
		if arg == value || strings.HasSuffix(arg, value) {
			return true
		}
	}
	return false
}

func TestExternalCommandsRejectMissingPaths(t *testing.T) {
	called := false
	runner := func(open.Request) error {
		called = true
		return nil
	}
	code, _, stderr := runWithRunner(t, runner, "-c", "open", filepath.Join(t.TempDir(), "missing"))
	if code != ExitRuntime || !strings.Contains(stderr, "missing") {
		t.Fatalf("exit = %d (stderr %q)", code, stderr)
	}
	if called {
		t.Fatal("runner was called for a missing path")
	}
}

func TestCompletionCommand(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		code, stdout, stderr := runCLI(t, "-c", "completion", shell)
		if code != ExitOK {
			t.Fatalf("%s exit = %d (stderr %q)", shell, code, stderr)
		}
		if len(strings.TrimSpace(stdout)) == 0 {
			t.Fatalf("%s produced no script", shell)
		}
	}
	code, _, stderr := runCLI(t, "-c", "completion", "tcsh")
	if code != ExitUsage || !strings.Contains(stderr, "unknown shell") {
		t.Fatalf("unknown shell exit = %d (stderr %q)", code, stderr)
	}
}

func TestTrashCommandGates(t *testing.T) {
	code, _, stderr := runCLI(t, "-c", "trash", "restore")
	if code != ExitUsage || !strings.Contains(stderr, "at least one name") {
		t.Fatalf("restore exit = %d (stderr %q)", code, stderr)
	}
	code, _, stderr = runCLI(t, "-c", "trash", "empty")
	if code != ExitUsage || !strings.Contains(stderr, "--yes") {
		t.Fatalf("empty exit = %d (stderr %q)", code, stderr)
	}
	code, _, stderr = runCLI(t, "-c", "clip")
	if code != ExitUsage || !strings.Contains(stderr, "at least one path") {
		t.Fatalf("clip exit = %d (stderr %q)", code, stderr)
	}
}

func TestDeleteGateFollowsInjectedTerminal(t *testing.T) {
	app := &App{}
	app.stdinTerminal = func() bool { return true }
	if err := app.confirmDeletion("delete", false, false, false); err != nil {
		t.Fatalf("TTY delete gate: %v", err)
	}
	app.stdinTerminal = func() bool { return false }
	err := app.confirmDeletion("delete", false, false, false)
	if err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Fatalf("non-TTY delete gate = %v", err)
	}
	if err := app.confirmDeletion("delete", false, true, false); err != nil {
		t.Fatalf("non-TTY delete with --yes: %v", err)
	}
	if err := app.confirmDeletion("delete", false, false, true); err != nil {
		t.Fatalf("dry-run delete gate: %v", err)
	}
	if err := app.confirmDeletion("delete", true, false, false); err == nil {
		t.Fatal("permanent delete without --yes was allowed")
	}
}
