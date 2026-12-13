package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
	"github.com/MPCodeWriter21/digo-tui/internal/fileops"
	"github.com/MPCodeWriter21/digo-tui/internal/platform"
	"github.com/MPCodeWriter21/digo-tui/internal/trash"
)

// mutationOperation is one planned or completed filesystem change.
type mutationOperation struct {
	Action      string `json:"action"`
	Source      string `json:"source,omitempty"`
	Destination string `json:"destination,omitempty"`
	Mode        string `json:"mode,omitempty"`
	Status      string `json:"status"`
	Error       string `json:"error,omitempty"`
}

// mutationData is the payload shared by every mutation command.
type mutationData struct {
	DryRun     bool                `json:"dry_run"`
	Operations []mutationOperation `json:"operations"`
	Succeeded  int                 `json:"succeeded"`
	Failed     int                 `json:"failed"`
}

func (d *mutationData) record(operation mutationOperation) {
	if operation.Status == "done" || operation.Status == "exists" {
		d.Succeeded++
	}
	if operation.Status == "failed" {
		d.Failed++
	}
	d.Operations = append(d.Operations, operation)
}

func (a *App) newMutationCommands() []*cobra.Command {
	return []*cobra.Command{
		a.newMkdirCommand(),
		a.newTouchCommand(),
		a.newRenameCommand(),
		a.newCopyCommand(),
		a.newMoveCommand(),
		a.newDeleteCommand(),
	}
}

// ---------------------------------------------------------------------------
// Shared helpers

// mutationPaths returns the positional paths, or the paths read from --from or
// --null. Mixing the two is a usage error.
func (a *App) mutationPaths(command string, args []string) ([]string, error) {
	if len(args) > 0 && (a.flags.From != "" || a.flags.Null) {
		return nil, usagef("%s takes path arguments or --from, not both", command)
	}
	if len(args) > 0 {
		return args, nil
	}
	paths, err := a.readInputPaths()
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, usagef("%s needs at least one path", command)
	}
	return paths, nil
}

// transferPaths splits the sources and the destination. With --from, the only
// positional argument is the destination.
func (a *App) transferPaths(command string, args []string) ([]string, string, error) {
	if a.flags.From != "" || a.flags.Null {
		if len(args) != 1 {
			return nil, "", usagef("%s --from needs exactly one destination argument", command)
		}
		sources, err := a.readInputPaths()
		if err != nil {
			return nil, "", err
		}
		if len(sources) == 0 {
			return nil, "", usagef("%s needs at least one source path", command)
		}
		return sources, args[0], nil
	}
	if len(args) < 2 {
		return nil, "", usagef("%s needs at least one source and one destination", command)
	}
	return args[:len(args)-1], args[len(args)-1], nil
}

func resolveMutationPath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", usagef("empty path")
	}
	expanded, err := platform.ExpandPath(raw)
	if err != nil {
		return "", usagef("resolve %s: %v", raw, err)
	}
	return expanded, nil
}

func isFilesystemRoot(path string) bool {
	cleaned := filepath.Clean(path)
	return filepath.VolumeName(cleaned)+string(filepath.Separator) == cleaned || cleaned == string(filepath.Separator)
}

func (a *App) stdinIsTerminal() bool {
	if a.stdinTerminal != nil {
		return a.stdinTerminal()
	}
	file, ok := a.in.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(file.Fd())
}

// confirmDeletion enforces the delete gate. Trash needs --yes only when stdin
// is not a terminal. Permanent deletion always needs both --permanent and
// --yes.
func (a *App) confirmDeletion(command string, permanent, yes, dryRun bool) error {
	if dryRun {
		return nil
	}
	if permanent {
		if !yes {
			return usagef("permanent deletion needs --permanent and --yes")
		}
		return nil
	}
	if !a.stdinIsTerminal() && !yes {
		return usagef("%s deletes to the trash; pass --yes when stdin is not a terminal", command)
	}
	return nil
}

func (a *App) printMutation(data mutationData) {
	if a.flags.JSON {
		return
	}
	if len(data.Operations) == 0 {
		a.printer.Notice("nothing to do")
		return
	}
	rows := make([][]string, 0, len(data.Operations))
	for _, operation := range data.Operations {
		rows = append(rows, []string{
			operation.Action,
			operation.Status,
			operation.Source,
			operation.Destination,
			operation.Mode,
			operation.Error,
		})
	}
	_ = a.printer.Table([]string{"Action", "Status", "Source", "Destination", "Mode", "Error"}, rows)
	for _, operation := range data.Operations {
		if operation.Status == "failed" {
			a.printer.Notice("failed %s %s: %s", operation.Action, operation.Source, operation.Error)
		}
	}
	verb := "done"
	if data.DryRun {
		verb = "planned"
	}
	a.printer.Summary("%d succeeded, %d failed (%s)", data.Succeeded, data.Failed, verb)
}

func (a *App) finishMutation(command string, data mutationData) error {
	if a.flags.JSON {
		if err := a.printer.Emit(command, "", data, mutationIssues(data)); err != nil {
			return err
		}
	}
	if data.Failed == 0 {
		return nil
	}
	code := ExitPartial
	if data.Succeeded == 0 {
		code = ExitRuntime
	}
	return &ExitError{
		Code:     code,
		Err:      fmt.Errorf("%d of %d operations failed", data.Failed, len(data.Operations)),
		Reported: true,
	}
}

func mutationIssues(data mutationData) []schema.Issue {
	issues := make([]schema.Issue, 0)
	for _, operation := range data.Operations {
		if operation.Status != "failed" {
			continue
		}
		issues = append(issues, schema.Issue{
			Op:      operation.Action,
			Path:    operation.Source,
			Message: operation.Error,
		})
	}
	return issues
}

// ---------------------------------------------------------------------------
// mkdir

func (a *App) newMkdirCommand() *cobra.Command {
	var (
		parents bool
		dryRun  bool
	)
	command := &cobra.Command{
		Use:   "mkdir PATH...",
		Short: "Create directories",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			paths, err := a.mutationPaths("mkdir", args)
			if err != nil {
				return err
			}
			data := mutationData{DryRun: dryRun, Operations: make([]mutationOperation, 0, len(paths))}
			for _, raw := range paths {
				path, err := resolveMutationPath(raw)
				if err != nil {
					data.record(mutationOperation{Action: "mkdir", Source: raw, Status: "failed", Error: err.Error()})
					continue
				}
				operation := mutationOperation{Action: "mkdir", Source: path, Destination: path}
				if dryRun {
					operation.Status = "planned"
					data.record(operation)
					continue
				}
				if info, err := os.Lstat(path); err == nil {
					if info.IsDir() && parents {
						operation.Status = "exists"
					} else {
						operation.Status = "failed"
						operation.Error = "path already exists"
					}
					data.record(operation)
					continue
				}
				if parents {
					err = os.MkdirAll(path, 0o755)
				} else {
					err = os.Mkdir(path, 0o755)
				}
				if err != nil {
					operation.Status = "failed"
					operation.Error = err.Error()
				} else {
					operation.Status = "done"
				}
				data.record(operation)
			}
			a.printMutation(data)
			return a.finishMutation("mkdir", data)
		},
	}
	command.Flags().BoolVarP(&parents, "parents", "p", false, "create missing parent directories")
	command.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan without changing anything")
	return command
}

// ---------------------------------------------------------------------------
// touch

func (a *App) newTouchCommand() *cobra.Command {
	var dryRun bool
	command := &cobra.Command{
		Use:   "touch PATH...",
		Short: "Create empty files or update modification times",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			paths, err := a.mutationPaths("touch", args)
			if err != nil {
				return err
			}
			data := mutationData{DryRun: dryRun, Operations: make([]mutationOperation, 0, len(paths))}
			for _, raw := range paths {
				path, err := resolveMutationPath(raw)
				if err != nil {
					data.record(mutationOperation{Action: "touch", Source: raw, Status: "failed", Error: err.Error()})
					continue
				}
				operation := mutationOperation{Action: "touch", Source: path, Destination: path}
				if dryRun {
					operation.Status = "planned"
					data.record(operation)
					continue
				}
				now := time.Now()
				if info, err := os.Lstat(path); err == nil {
					if info.IsDir() {
						operation.Status = "failed"
						operation.Error = "path is a directory"
					} else if err := os.Chtimes(path, now, now); err != nil {
						operation.Status = "failed"
						operation.Error = err.Error()
					} else {
						operation.Status = "done"
					}
					data.record(operation)
					continue
				}
				file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
				if err != nil {
					operation.Status = "failed"
					operation.Error = err.Error()
				} else {
					if closeErr := file.Close(); closeErr != nil {
						operation.Status = "failed"
						operation.Error = closeErr.Error()
					} else {
						operation.Status = "done"
					}
				}
				data.record(operation)
			}
			a.printMutation(data)
			return a.finishMutation("touch", data)
		},
	}
	command.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan without changing anything")
	return command
}

// ---------------------------------------------------------------------------
// rename

func (a *App) newRenameCommand() *cobra.Command {
	var (
		dryRun bool
		force  bool
	)
	command := &cobra.Command{
		Use:   "rename SOURCE NAME",
		Short: "Rename or move one path",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var source, destination string
			if a.flags.From != "" || a.flags.Null {
				if len(args) != 1 {
					return usagef("rename --from needs exactly one name argument")
				}
				paths, err := a.readInputPaths()
				if err != nil {
					return err
				}
				if len(paths) != 1 {
					return usagef("rename --from needs exactly one source path")
				}
				source, destination = paths[0], args[0]
			} else {
				if len(args) != 2 {
					return usagef("rename needs a source and a new name")
				}
				source, destination = args[0], args[1]
			}

			resolvedSource, err := resolveMutationPath(source)
			if err != nil {
				return err
			}
			target := destination
			if !filepath.IsAbs(target) && !strings.ContainsRune(target, filepath.Separator) {
				target = filepath.Join(filepath.Dir(resolvedSource), target)
			}
			if info, err := os.Stat(target); err == nil && info.IsDir() {
				target = filepath.Join(target, filepath.Base(resolvedSource))
			}
			resolvedTarget, err := resolveMutationPath(target)
			if err != nil {
				return err
			}

			data := mutationData{DryRun: dryRun, Operations: make([]mutationOperation, 0, 1)}
			operation := mutationOperation{
				Action: "rename", Source: resolvedSource, Destination: resolvedTarget,
			}
			if dryRun {
				operation.Status = "planned"
				data.record(operation)
			} else if err := prepareTransfer(resolvedSource, resolvedTarget, force); err != nil {
				operation.Status = "failed"
				operation.Error = err.Error()
				data.record(operation)
			} else if err := fileops.Move(resolvedSource, resolvedTarget); err != nil {
				operation.Status = "failed"
				operation.Error = err.Error()
				data.record(operation)
			} else {
				operation.Status = "done"
				data.record(operation)
			}
			a.printMutation(data)
			return a.finishMutation("rename", data)
		},
	}
	command.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan without changing anything")
	command.Flags().BoolVarP(&force, "force", "f", false, "replace an existing destination")
	return command
}

// prepareTransfer enforces the overwrite rule and removes the destination when
// force is set. The source and destination must not be the same path, and the
// source must exist before the destination is touched.
func prepareTransfer(source, destination string, force bool) error {
	if source == destination {
		return errors.New("source and destination are the same path")
	}
	if _, err := os.Lstat(source); err != nil {
		return err
	}
	if _, err := os.Lstat(destination); err == nil {
		if !force {
			return fmt.Errorf("%s already exists; pass --force to replace it", destination)
		}
		if err := os.RemoveAll(destination); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// ---------------------------------------------------------------------------
// copy and move

func (a *App) newCopyCommand() *cobra.Command {
	return a.newTransferCommand("copy")
}

func (a *App) newMoveCommand() *cobra.Command {
	return a.newTransferCommand("move")
}

func (a *App) newTransferCommand(action string) *cobra.Command {
	var (
		dryRun bool
		force  bool
	)
	command := &cobra.Command{
		Use:   action + " SOURCE... DESTINATION",
		Short: strings.ToUpper(action[:1]) + action[1:] + " files and directory trees",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			sources, rawDestination, err := a.transferPaths(action, args)
			if err != nil {
				return err
			}
			destination, err := resolveMutationPath(rawDestination)
			if err != nil {
				return err
			}

			destinationInfo, statErr := os.Stat(destination)
			destinationIsDir := statErr == nil && destinationInfo.IsDir()
			if !destinationIsDir && len(sources) > 1 {
				return usagef("%s with several sources needs a destination directory", action)
			}

			data := mutationData{DryRun: dryRun, Operations: make([]mutationOperation, 0, len(sources))}
			for _, raw := range sources {
				source, err := resolveMutationPath(raw)
				if err != nil {
					data.record(mutationOperation{Action: action, Source: raw, Status: "failed", Error: err.Error()})
					continue
				}
				target := destination
				if destinationIsDir {
					target = filepath.Join(destination, filepath.Base(source))
				}
				operation := mutationOperation{Action: action, Source: source, Destination: target}
				if dryRun {
					operation.Status = "planned"
					data.record(operation)
					continue
				}
				if err := prepareTransfer(source, target, force); err != nil {
					operation.Status = "failed"
					operation.Error = err.Error()
					data.record(operation)
					continue
				}
				if action == "copy" {
					err = fileops.Copy(source, target)
				} else {
					err = fileops.Move(source, target)
				}
				if err != nil {
					operation.Status = "failed"
					operation.Error = err.Error()
				} else {
					operation.Status = "done"
				}
				data.record(operation)
			}
			a.printMutation(data)
			return a.finishMutation(action, data)
		},
	}
	command.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan without changing anything")
	command.Flags().BoolVarP(&force, "force", "f", false, "replace existing destinations")
	return command
}

// ---------------------------------------------------------------------------
// delete

func (a *App) newDeleteCommand() *cobra.Command {
	var (
		permanent bool
		yes       bool
		dryRun    bool
	)
	command := &cobra.Command{
		Use:   "delete PATH...",
		Short: "Move paths to the trash or delete them permanently",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			paths, err := a.mutationPaths("delete", args)
			if err != nil {
				return err
			}
			resolved := make([]string, 0, len(paths))
			for _, raw := range paths {
				path, err := resolveMutationPath(raw)
				if err != nil {
					return err
				}
				if isFilesystemRoot(path) {
					return runtimef("refusing to delete the filesystem root %s", path)
				}
				resolved = append(resolved, path)
			}

			mode := trash.ModeTrash
			if permanent {
				mode = trash.ModePermanent
			}
			if err := a.confirmDeletion("delete", permanent, yes, dryRun); err != nil {
				return err
			}

			data := mutationData{DryRun: dryRun, Operations: make([]mutationOperation, 0, len(resolved))}
			for _, path := range resolved {
				data.record(mutationOperation{Action: "delete", Source: path, Mode: mode.String(), Status: "planned"})
			}

			if dryRun {
				data.Succeeded = 0
				a.printMutation(data)
				return a.finishMutation("delete", data)
			}

			result, err := trash.Delete(cmd.Context(), resolved, mode)
			if err != nil {
				return runtimef("%v", err)
			}
			data = mutationData{Operations: make([]mutationOperation, 0, len(resolved))}
			for _, path := range result.Succeeded {
				data.record(mutationOperation{Action: "delete", Source: path, Mode: mode.String(), Status: "done"})
			}
			for _, failure := range result.Failed {
				data.record(mutationOperation{
					Action: "delete", Source: failure.Path, Mode: mode.String(),
					Status: "failed", Error: failure.Err.Error(),
				})
			}
			a.printMutation(data)
			return a.finishMutation("delete", data)
		},
	}
	command.Flags().BoolVar(&permanent, "permanent", false, "delete immediately instead of moving to the trash")
	command.Flags().BoolVarP(&yes, "yes", "y", false, "confirm deletion without a terminal")
	command.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan without removing anything")
	return command
}
