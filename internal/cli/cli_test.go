package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
	"github.com/MPCodeWriter21/digo-tui/internal/config"
)

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Execute(args, strings.NewReader(""), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestCLICommandsRequireTheFlag(t *testing.T) {
	code, stdout, stderr := runCLI(t, "version")
	if code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "add -c") {
		t.Fatalf("stderr does not show the hint: %q", stderr)
	}
}

func TestBareCLIFlagPrintsHelp(t *testing.T) {
	code, stdout, stderr := runCLI(t, "-c")
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitOK, stderr)
	}
	if !strings.Contains(stdout, "Available Commands") || !strings.Contains(stdout, "version") {
		t.Fatalf("help is missing the command list:\n%s", stdout)
	}
}

func TestVersionCommand(t *testing.T) {
	code, stdout, stderr := runCLI(t, "-c", "version")
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitOK, stderr)
	}
	if !strings.HasPrefix(stdout, "digo ") {
		t.Fatalf("stdout = %q, want a build stamp", stdout)
	}
}

func TestVersionJSONEnvelope(t *testing.T) {
	code, stdout, _ := runCLI(t, "-c", "version", "--json")
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d", code, ExitOK)
	}
	var envelope schema.Envelope
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("decode envelope: %v\n%s", err, stdout)
	}
	if envelope.Schema != schema.Version {
		t.Fatalf("schema = %q, want %q", envelope.Schema, schema.Version)
	}
	if envelope.Command != "version" {
		t.Fatalf("command = %q, want version", envelope.Command)
	}
	if envelope.Errors == nil || len(envelope.Errors) != 0 {
		t.Fatalf("errors = %#v, want an empty array", envelope.Errors)
	}
}

func TestJSONFatalErrorUsesTheEnvelope(t *testing.T) {
	code, stdout, stderr := runCLI(t, "-c", "missing-command", "--json")
	if code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
	var envelope schema.Envelope
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("decode envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Errors) != 1 || !envelope.Errors[0].Fatal {
		t.Fatalf("errors = %#v, want one fatal issue", envelope.Errors)
	}
	if envelope.Command != "missing-command" {
		t.Fatalf("command = %q, want missing-command", envelope.Command)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty in JSON mode", stderr)
	}
}

func TestInvalidProgressIsUsageError(t *testing.T) {
	code, _, stderr := runCLI(t, "-c", "version", "--progress", "sometimes")
	if code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
	if !strings.Contains(stderr, "--progress") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestResolveDirectoryUsesProjectConfig(t *testing.T) {
	dir := t.TempDir()
	content := "[analysis]\nmax_depth = 3\nworkers = 2\n\n[duplicates]\nmin_size = 2048\n"
	if err := os.WriteFile(filepath.Join(dir, config.ProjectFileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	program := NewProgram(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	runtime, err := program.app.ResolveDirectory(nil, dir)
	if err != nil {
		t.Fatalf("ResolveDirectory: %v", err)
	}
	if runtime.MaxDepth != 3 {
		t.Fatalf("MaxDepth = %d, want 3", runtime.MaxDepth)
	}
	if runtime.Workers != 2 {
		t.Fatalf("Workers = %d, want 2", runtime.Workers)
	}
	if runtime.Config.Duplicates.MinSize != 2048 {
		t.Fatalf("MinSize = %d, want 2048", runtime.Config.Duplicates.MinSize)
	}
	if filepath.Clean(runtime.Root) != filepath.Clean(dir) {
		t.Fatalf("Root = %q, want %q", runtime.Root, dir)
	}
}

func TestResolveDirectoryNoConfigSkipsProjectFile(t *testing.T) {
	dir := t.TempDir()
	content := "[analysis]\nmax_depth = 9\n"
	if err := os.WriteFile(filepath.Join(dir, config.ProjectFileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	program := NewProgram(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	program.app.flags.NoConfig = true
	runtime, err := program.app.ResolveDirectory(nil, dir)
	if err != nil {
		t.Fatalf("ResolveDirectory: %v", err)
	}
	if runtime.MaxDepth != 0 {
		t.Fatalf("MaxDepth = %d, want the default 0", runtime.MaxDepth)
	}
}

func TestResolveDirectoryRejectsMissingExplicitConfig(t *testing.T) {
	program := NewProgram(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	program.app.flags.ConfigPath = filepath.Join(t.TempDir(), "missing.toml")
	if _, err := program.app.ResolveDirectory(nil, t.TempDir()); err == nil {
		t.Fatal("missing explicit config was accepted")
	}
}

func TestBuildFiltersOverridesConfigRules(t *testing.T) {
	cfg := config.Defaults()
	cfg.Filters.Includes = []config.FilterRule{{Pattern: "*.txt"}}

	var flags GlobalFlags
	cmd := &cobra.Command{Use: "probe"}
	flags.bind(cmd.Flags())
	if err := cmd.Flags().Parse([]string{"--include", "*.go", "--exclude", "vendor/*"}); err != nil {
		t.Fatal(err)
	}
	app := &App{flags: flags}
	set, err := app.buildFilters(cmd, cfg)
	if err != nil {
		t.Fatalf("buildFilters: %v", err)
	}
	if len(set.Includes) != 1 || set.Includes[0].Pattern != "*.go" {
		t.Fatalf("Includes = %#v, want the CLI pattern", set.Includes)
	}
	if len(set.Excludes) != 1 || set.Excludes[0].Pattern != "vendor/*" {
		t.Fatalf("Excludes = %#v, want the CLI pattern", set.Excludes)
	}
}

func TestPersistentFlagsReachChildCommands(t *testing.T) {
	program := NewProgram(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	dir := t.TempDir()
	probe := &cobra.Command{
		Use: "probe",
		RunE: func(cmd *cobra.Command, _ []string) error {
			runtime, err := program.app.ResolveDirectory(cmd, dir)
			if err != nil {
				return err
			}
			if runtime.MaxDepth != 4 {
				t.Fatalf("MaxDepth = %d, want 4", runtime.MaxDepth)
			}
			if runtime.Workers != 6 {
				t.Fatalf("Workers = %d, want 6", runtime.Workers)
			}
			if len(runtime.Filters.Includes) != 1 || runtime.Filters.Includes[0].Pattern != "*.go" {
				t.Fatalf("Includes = %#v, want the CLI pattern", runtime.Filters.Includes)
			}
			return nil
		},
	}
	program.Root().AddCommand(probe)
	program.Root().SetArgs([]string{"-c", "probe", "--no-config", "--depth", "4", "--jobs", "6", "--include", "*.go"})
	if err := program.Root().Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
}
