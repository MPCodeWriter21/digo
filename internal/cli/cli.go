// Package cli implements Digo's scriptable command-line interface.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	apppkg "github.com/MPCodeWriter21/digo-tui/internal/app"
	"github.com/MPCodeWriter21/digo-tui/internal/cli/output"
	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
	"github.com/MPCodeWriter21/digo-tui/internal/open"
	"github.com/MPCodeWriter21/digo-tui/internal/version"
)

// App owns the command tree and the shared command state.
type App struct {
	in       io.Reader
	out      io.Writer
	errOut   io.Writer
	root     *cobra.Command
	flags    GlobalFlags
	printer  *output.Printer
	active   string
	args     []string
	external open.Runner
	// stdinTerminal overrides the terminal check in tests.
	stdinTerminal func() bool
}

// Program is one independent invocation of the command tree.
type Program struct {
	app *App
}

// NewProgram builds a command tree bound to the supplied streams. Tests use it
// directly so no process globals are touched.
func NewProgram(in io.Reader, out, errOut io.Writer) *Program {
	if in == nil {
		in = os.Stdin
	}
	if out == nil {
		out = os.Stdout
	}
	if errOut == nil {
		errOut = os.Stderr
	}
	app := &App{in: in, out: out, errOut: errOut}
	root := &cobra.Command{
		Use:           "digo [path]",
		Short:         "Analyze and manage the files on your disk",
		Long:          "Digo is a terminal UI for exploring files, finding duplicates and useless files, and seeing what takes space.",
		Version:       version.String(),
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          maxArgs(1),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return app.preRun(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if app.flags.CLI {
				if len(args) > 0 {
					return usagef("unknown command %q; run %s -c --help", args[0], app.root.Name())
				}
				return cmd.Help()
			}
			path := "."
			if len(args) == 1 {
				path = args[0]
			}
			return apppkg.Run(apppkg.Options{Path: path, ConfigPath: app.flags.ConfigPath})
		},
		Example: `  digo .                     open the TUI in the current directory
  digo -c version            print the build stamp
  digo -c dupes . --json     find duplicate files as JSON`,
	}
	app.root = root
	app.flags.bind(root.PersistentFlags())
	root.SetOut(out)
	root.SetErr(errOut)
	root.SetVersionTemplate("{{.Version}}\n")
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &ExitError{Code: ExitUsage, Err: err}
	})
	root.AddCommand(app.newVersionCommand())
	root.AddCommand(app.newAnalysisCommands()...)
	root.AddCommand(app.newListingCommands()...)
	root.AddCommand(app.newMetadataCommands()...)
	root.AddCommand(app.newMutationCommands()...)
	root.AddCommand(app.newBatchCommands()...)
	root.AddCommand(app.newSystemCommands()...)
	return &Program{app: app}
}

// SetRunner replaces the external command runner. Tests use it to observe the
// command that would run without starting a process.
func (p *Program) SetRunner(runner open.Runner) { p.app.external = runner }

// SetStdinTerminal overrides the terminal detection. Tests use it to simulate a
// TTY or a pipe.
func (p *Program) SetStdinTerminal(isTerminal func() bool) { p.app.stdinTerminal = isTerminal }

// Execute runs one process invocation and returns its exit code.
func Execute(args []string, in io.Reader, out, errOut io.Writer) int {
	program := NewProgram(in, out, errOut)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := program.ExecuteContext(ctx, args); err != nil {
		return program.reportError(err)
	}
	return ExitOK
}

// ExecuteContext runs the command tree with an explicit context.
func (p *Program) ExecuteContext(ctx context.Context, args []string) error {
	p.app.args = append([]string(nil), args...)
	p.app.root.SetArgs(args)
	err := p.app.root.ExecuteContext(ctx)
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return &ExitError{Code: ExitInterrupted, Err: errors.New("interrupted")}
	}
	return err
}

// Root exposes the command tree for wiring and tests.
func (p *Program) Root() *cobra.Command { return p.app.root }

func (p *Program) reportError(err error) int {
	code := ExitRuntime
	var exitErr *ExitError
	if errors.As(err, &exitErr) {
		code = exitErr.Code
		if exitErr.Reported {
			return code
		}
	} else if isUsageError(err) {
		code = ExitUsage
	}

	if p.app.flags.CLI && p.app.flags.JSON {
		p.app.ensurePrinter()
		if emitErr := p.app.printer.EmitFatal(p.app.commandName(), err); emitErr == nil {
			return code
		}
	}
	_, _ = fmt.Fprintf(p.app.errOut, "digo: %v\n", err)
	return code
}

func (a *App) preRun(cmd *cobra.Command, _ []string) error {
	if cmd == a.root {
		return nil
	}
	if !a.flags.CLI {
		name := strings.TrimPrefix(cmd.CommandPath(), a.root.Name()+" ")
		return usagef("%s runs in CLI mode; add -c: digo -c %s", name, name)
	}
	if err := a.validateGlobals(); err != nil {
		return err
	}
	a.active = strings.TrimPrefix(cmd.CommandPath(), a.root.Name()+" ")
	a.ensurePrinter()
	return nil
}

func (a *App) ensurePrinter() {
	if a.printer != nil {
		return
	}
	a.printer = output.New(output.Options{
		Out:      a.out,
		Err:      a.errOut,
		JSON:     a.flags.JSON,
		Quiet:    a.flags.Quiet,
		NoColor:  a.flags.NoColor,
		Progress: a.flags.Progress,
	})
}

func (a *App) commandName() string {
	if a.active != "" {
		return a.active
	}
	return a.firstCommand()
}

// firstCommand finds the first positional argument while skipping flags and
// their values. It names the failing command in a fatal JSON envelope.
func (a *App) firstCommand() string {
	for index := 0; index < len(a.args); index++ {
		arg := a.args[index]
		if arg == "--" {
			if index+1 < len(a.args) {
				return a.args[index+1]
			}
			return ""
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			return arg
		}
		name := strings.TrimLeft(arg, "-")
		if before, _, ok := strings.Cut(name, "="); ok {
			name = before
		}
		flag := a.root.PersistentFlags().Lookup(name)
		if flag != nil && !strings.Contains(arg, "=") && flag.NoOptDefVal == "" {
			index++
		}
	}
	return ""
}

func (a *App) newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the build stamp",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			a.ensurePrinter()
			if a.flags.JSON {
				return a.printer.Emit("version", "", schema.VersionData{
					Version: version.Version,
					Commit:  version.Commit,
					Date:    version.Date,
				}, nil)
			}
			_, err := fmt.Fprintln(a.out, version.String())
			return err
		},
	}
}

func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usagef("%s does not accept arguments", cmd.CommandPath())
	}
	return nil
}

func maxArgs(limit int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) > limit {
			return usagef("%s accepts at most %d argument(s)", cmd.CommandPath(), limit)
		}
		return nil
	}
}

func isUsageError(err error) bool {
	message := err.Error()
	prefixes := []string{
		"unknown command",
		"unknown flag",
		"unknown shorthand flag",
		"flag needs an argument",
		"invalid argument",
		"requires at least",
		"requires exactly",
		"accepts ",
		"accepts at most",
		"accepts between",
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(message, prefix) {
			return true
		}
	}
	return false
}
