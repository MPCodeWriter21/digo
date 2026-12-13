package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
	"github.com/MPCodeWriter21/digo-tui/internal/clipboard"
	"github.com/MPCodeWriter21/digo-tui/internal/config"
	"github.com/MPCodeWriter21/digo-tui/internal/info"
	"github.com/MPCodeWriter21/digo-tui/internal/open"
	"github.com/MPCodeWriter21/digo-tui/internal/reveal"
	"github.com/MPCodeWriter21/digo-tui/internal/trash"
)

func (a *App) newSystemCommands() []*cobra.Command {
	return []*cobra.Command{
		a.newOpenCommand(),
		a.newRevealCommand(),
		a.newEditCommand(),
		a.newShellCommand(),
		a.newClipCommand(),
		a.newTrashCommand(),
		a.newConfigCommand(),
		a.newCompletionCommand(),
	}
}

func (a *App) runExternal(name string, args []string, dir string) error {
	runner := a.external
	if runner == nil {
		runner = open.Exec
	}
	return runner(open.Request{
		Name: name, Args: args, Dir: dir,
		Stdin: a.in, Stdout: a.out, Stderr: a.errOut,
	})
}

func (a *App) launchPath(command string, args []string, kind string) error {
	if len(args) != 1 {
		return usagef("%s needs exactly one path", command)
	}
	path, err := resolveMutationPath(args[0])
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return runtimef("path %s: %v", path, err)
	}
	if kind == "shell" && !info.IsDir() {
		return usagef("shell needs a directory")
	}
	if kind == "edit" && info.IsDir() {
		return usagef("edit needs a file")
	}
	var name string
	var parameters []string
	var ok bool
	dir := ""
	switch kind {
	case "open":
		name, parameters, ok = open.Command(runtime.GOOS, path)
	case "reveal":
		name, parameters, ok = reveal.Command(runtime.GOOS, path)
	case "edit":
		name, parameters, ok = open.EditorCommand()
		if ok {
			parameters = append(parameters, path)
		}
		dir = filepath.Dir(path)
	case "shell":
		name, parameters, ok = open.ShellCommand()
		dir = path
	}
	if !ok {
		return runtimef("%s is not supported on this platform", command)
	}
	data := struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
		Dir     string   `json:"dir,omitempty"`
		Path    string   `json:"path"`
	}{Command: name, Args: parameters, Dir: dir, Path: path}
	if !a.flags.JSON {
		a.printer.Summary("%s %s", name, strings.Join(parameters, " "))
	}
	if err := a.runExternal(name, parameters, dir); err != nil {
		return runtimef("%s: %v", command, err)
	}
	return a.emitJSON(command, "", data)
}

func (a *App) newOpenCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "open PATH",
		Short: "Open a path in the default application",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			return a.launchPath("open", args, "open")
		},
	}
}

func (a *App) newRevealCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "reveal PATH",
		Short: "Reveal a path in the file manager",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			return a.launchPath("reveal", args, "reveal")
		},
	}
}

func (a *App) newEditCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "edit PATH",
		Short: "Open one file in $VISUAL or $EDITOR",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			return a.launchPath("edit", args, "edit")
		},
	}
}

func (a *App) newShellCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "shell [path]",
		Short: "Open an interactive shell in a directory",
		Args:  maxArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				args = []string{"."}
			}
			return a.launchPath("shell", args, "shell")
		},
	}
}

func (a *App) newClipCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "clip [PATH...]",
		Short: "Copy paths to the system clipboard",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			paths, err := a.mutationPaths("clip", args)
			if err != nil {
				return err
			}
			resolved := make([]string, 0, len(paths))
			for _, path := range paths {
				absolute, err := resolveMutationPath(path)
				if err != nil {
					return err
				}
				resolved = append(resolved, absolute)
			}
			text := strings.Join(resolved, "\n")
			if err := clipboard.Copy(text); err != nil {
				return runtimef("%v", err)
			}
			data := struct {
				Paths []string `json:"paths"`
				Count int      `json:"count"`
			}{Paths: resolved, Count: len(resolved)}
			if !a.flags.JSON {
				a.printer.Summary("Copied %d paths to the clipboard", len(resolved))
			}
			return a.emitJSON("clip", "", data)
		},
	}
	return command
}

// ---------------------------------------------------------------------------
// trash

type trashEntryData struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	OriginalPath string `json:"original_path,omitempty"`
	DeletedAt    string `json:"deleted_at,omitempty"`
	Size         int64  `json:"size"`
	Directory    bool   `json:"directory"`
}

type trashListData struct {
	Entries []trashEntryData `json:"entries"`
	Total   int              `json:"total"`
}

func toTrashEntry(entry trash.Entry) trashEntryData {
	return trashEntryData{
		Name:         entry.Name,
		Path:         entry.Path,
		OriginalPath: entry.OriginalPath,
		DeletedAt:    formatTime(entry.DeletedAt),
		Size:         entry.Size,
		Directory:    entry.Directory,
	}
}

func (a *App) newTrashCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "trash",
		Short: "List, restore, or empty the operating system trash",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	command.AddCommand(a.newTrashListCommand(), a.newTrashRestoreCommand(), a.newTrashEmptyCommand())
	return command
}

func (a *App) newTrashListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List trashed items",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			entries, listErr := trash.List()
			data := trashListData{Entries: make([]trashEntryData, 0, len(entries)), Total: len(entries)}
			for _, entry := range entries {
				data.Entries = append(data.Entries, toTrashEntry(entry))
			}
			if !a.flags.JSON {
				if len(data.Entries) == 0 {
					a.printer.Notice("trash is empty")
				} else {
					rows := make([][]string, 0, len(data.Entries))
					for _, entry := range data.Entries {
						rows = append(rows, []string{
							entry.Name, entry.DeletedAt, info.FormatSize(entry.Size),
							entry.OriginalPath, entry.Path,
						})
					}
					_ = a.printer.Table([]string{"Name", "Deleted", "Size", "Original", "Trash"}, rows)
					a.printer.Summary("%d items", data.Total)
				}
			}
			issues := make([]schema.Issue, 0)
			if listErr != nil {
				issues = append(issues, schema.Issue{Op: "list", Message: listErr.Error()})
			}
			return a.finishIssues("trash list", "", data, issues)
		},
	}
}

type trashRestoreData struct {
	Restored []struct {
		Name   string `json:"name"`
		Target string `json:"target"`
	} `json:"restored"`
	Failed []string `json:"failed,omitempty"`
}

func (a *App) newTrashRestoreCommand() *cobra.Command {
	var (
		all   bool
		to    string
		force bool
	)
	command := &cobra.Command{
		Use:   "restore NAME...",
		Short: "Restore trashed items to their original paths",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if !all && len(args) == 0 {
				return usagef("trash restore needs at least one name, or --all")
			}
			entries, listErr := trash.List()
			if listErr != nil {
				return runtimef("%v", listErr)
			}
			selected := make([]trash.Entry, 0, len(entries))
			if all {
				selected = entries
			} else {
				for _, name := range args {
					entry, ok := matchTrashEntry(entries, name)
					if !ok {
						return usagef("trash has no item named %q", name)
					}
					selected = append(selected, entry)
				}
			}
			if len(selected) == 0 {
				return runtimef("trash is empty")
			}
			result, err := trash.Restore(context.Background(), selected, force, to)
			if err != nil {
				return runtimef("%v", err)
			}
			data := trashRestoreData{Restored: make([]struct {
				Name   string `json:"name"`
				Target string `json:"target"`
			}, 0, len(result.Restored)), Failed: make([]string, 0)}
			for _, entry := range result.Restored {
				data.Restored = append(data.Restored, struct {
					Name   string `json:"name"`
					Target string `json:"target"`
				}{Name: entry.Entry.Name, Target: entry.Target})
			}
			for _, failure := range result.Failed {
				data.Failed = append(data.Failed, failure.Error())
			}
			if !a.flags.JSON {
				rows := make([][]string, 0, len(data.Restored))
				for _, entry := range data.Restored {
					rows = append(rows, []string{entry.Name, entry.Target})
				}
				if len(rows) > 0 {
					_ = a.printer.Table([]string{"Name", "Restored to"}, rows)
				}
				for _, message := range data.Failed {
					a.printer.Notice("%s", message)
				}
				a.printer.Summary("%d restored, %d failed", len(data.Restored), len(data.Failed))
			}
			issues := make([]schema.Issue, 0, len(result.Failed))
			for _, failure := range result.Failed {
				issues = append(issues, schema.Issue{Op: "restore", Path: failure.Path, Message: failure.Err.Error()})
			}
			if a.flags.JSON {
				if err := a.printer.Emit("trash restore", "", data, issues); err != nil {
					return err
				}
			}
			if len(result.Failed) == 0 {
				return nil
			}
			code := ExitPartial
			if len(result.Restored) == 0 {
				code = ExitRuntime
			}
			return &ExitError{Code: code, Err: fmt.Errorf("%d items were not restored", len(result.Failed)), Reported: true}
		},
	}
	command.Flags().BoolVar(&all, "all", false, "restore every trashed item")
	command.Flags().StringVar(&to, "to", "", "restore into this directory instead of the original paths")
	command.Flags().BoolVarP(&force, "force", "f", false, "replace an existing target")
	return command
}

func matchTrashEntry(entries []trash.Entry, name string) (trash.Entry, bool) {
	for _, entry := range entries {
		if entry.Name == name || filepath.Base(entry.OriginalPath) == name {
			return entry, true
		}
	}
	return trash.Entry{}, false
}

func (a *App) newTrashEmptyCommand() *cobra.Command {
	var yes bool
	command := &cobra.Command{
		Use:   "empty",
		Short: "Delete every trashed item",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if !a.stdinIsTerminal() && !yes {
				return usagef("trash empty removes every trashed item; pass --yes when stdin is not a terminal")
			}
			removed, err := trash.Empty(context.Background())
			data := struct {
				Removed int `json:"removed"`
			}{Removed: removed}
			if !a.flags.JSON {
				a.printer.Summary("Removed %d items from the trash", removed)
			}
			if emitErr := a.emitJSON("trash empty", "", data); emitErr != nil {
				return emitErr
			}
			if err != nil {
				code := ExitRuntime
				if removed > 0 {
					code = ExitPartial
				}
				return &ExitError{Code: code, Err: err, Reported: true}
			}
			return nil
		},
	}
	command.Flags().BoolVarP(&yes, "yes", "y", false, "confirm emptying the trash")
	return command
}

// ---------------------------------------------------------------------------
// config

type configPathData struct {
	ReadPath  string `json:"read_path"`
	WritePath string `json:"write_path"`
	Exists    bool   `json:"exists"`
	Explicit  bool   `json:"explicit"`
}

type configShowData struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
	TOML   string `json:"toml"`
}

type configValueData struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

func (a *App) newConfigCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "config",
		Short: "Show, validate, read, or change the configuration",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	command.AddCommand(
		a.newConfigShowCommand(),
		a.newConfigPathCommand(),
		a.newConfigValidateCommand(),
		a.newConfigGetCommand(),
		a.newConfigSetCommand(),
		a.newConfigEditCommand(),
	)
	return command
}

func (a *App) configLocation() (config.Location, error) {
	if a.flags.NoConfig {
		return config.Location{}, usagef("--no-config cannot be used with config commands")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return config.Location{}, runtimef("working directory: %v", err)
	}
	location, err := (config.Locator{}).Resolve(cwd, a.flags.ConfigPath)
	if err != nil {
		return config.Location{}, runtimef("%v", err)
	}
	return location, nil
}

func (a *App) loadConfig() (config.Location, config.Config, error) {
	location, err := a.configLocation()
	if err != nil {
		return config.Location{}, config.Config{}, err
	}
	if a.flags.ConfigPath != "" && !location.Found {
		return config.Location{}, config.Config{}, usagef("config file %s not found", location.WritePath)
	}
	cfg := config.Defaults()
	if location.Found {
		cfg, err = config.Load(location.ReadPath)
		if err != nil {
			return config.Location{}, config.Config{}, runtimef("%v", err)
		}
	}
	return location, cfg, nil
}

func (a *App) newConfigPathCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print the resolved configuration paths",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			location, err := a.configLocation()
			if err != nil {
				return err
			}
			data := configPathData{
				ReadPath: location.ReadPath, WritePath: location.WritePath,
				Exists: location.Found, Explicit: location.Explicit,
			}
			if !a.flags.JSON {
				a.printer.Summary("read:  %s", data.ReadPath)
				a.printer.Summary("write: %s", data.WritePath)
			}
			return a.emitJSON("config path", "", data)
		},
	}
}

func (a *App) newConfigShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Print the active configuration as TOML",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			location, cfg, err := a.loadConfig()
			if err != nil {
				return err
			}
			encoded, err := config.Encode(cfg)
			if err != nil {
				return runtimef("%v", err)
			}
			data := configShowData{Path: location.ReadPath, Exists: location.Found, TOML: string(encoded)}
			if !a.flags.JSON {
				a.printer.Summary("%s", strings.TrimRight(data.TOML, "\n"))
			}
			return a.emitJSON("config show", "", data)
		},
	}
}

func (a *App) newConfigValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Validate the active configuration",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			location, cfg, err := a.loadConfig()
			if err != nil {
				return err
			}
			if err := cfg.Validate(); err != nil {
				return runtimef("invalid config %s: %v", location.ReadPath, err)
			}
			data := struct {
				Path  string `json:"path"`
				Valid bool   `json:"valid"`
			}{Path: location.ReadPath, Valid: true}
			if !a.flags.JSON {
				a.printer.Summary("%s is valid", location.ReadPath)
			}
			return a.emitJSON("config validate", "", data)
		},
	}
}

func (a *App) newConfigGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "get KEY",
		Short: "Print one configuration value",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			_, cfg, err := a.loadConfig()
			if err != nil {
				return err
			}
			value, err := configFieldValue(&cfg, args[0])
			if err != nil {
				return usagef("%v", err)
			}
			data := configValueData{Key: args[0], Value: printableValue(value)}
			if !a.flags.JSON {
				a.printer.Summary("%v", data.Value)
			}
			return a.emitJSON("config get", "", data)
		},
	}
}

func (a *App) newConfigSetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "set KEY VALUE",
		Short: "Set one configuration value and save the file",
		Args:  cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			location, cfg, err := a.loadConfig()
			if err != nil {
				return err
			}
			value, err := setConfigField(&cfg, args[0], args[1])
			if err != nil {
				return usagef("%v", err)
			}
			if err := cfg.Validate(); err != nil {
				return usagef("invalid value for %s: %v", args[0], err)
			}
			if err := config.Save(location.WritePath, cfg); err != nil {
				return runtimef("save %s: %v", location.WritePath, err)
			}
			data := configValueData{Key: args[0], Value: printableValue(value)}
			if !a.flags.JSON {
				a.printer.Summary("Set %s = %v in %s", args[0], data.Value, location.WritePath)
			}
			return a.emitJSON("config set", "", data)
		},
	}
}

func (a *App) newConfigEditCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "edit",
		Short: "Open the configuration file in $VISUAL or $EDITOR",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			location, cfg, err := a.loadConfig()
			if err != nil {
				return err
			}
			if !location.Found {
				if err := config.Save(location.WritePath, cfg); err != nil {
					return runtimef("create %s: %v", location.WritePath, err)
				}
			}
			name, args, ok := open.EditorCommand()
			if !ok {
				return runtimef("set $VISUAL or $EDITOR to choose an editor")
			}
			args = append(args, location.WritePath)
			if err := a.runExternal(name, args, filepath.Dir(location.WritePath)); err != nil {
				return runtimef("edit %s: %v", location.WritePath, err)
			}
			return a.emitJSON("config edit", "", configPathData{
				ReadPath: location.ReadPath, WritePath: location.WritePath,
				Exists: true, Explicit: location.Explicit,
			})
		},
	}
}

// configFieldValue walks a dotted TOML key through the configuration struct.
func configFieldValue(cfg *config.Config, key string) (reflect.Value, error) {
	value := reflect.ValueOf(cfg).Elem()
	parts := strings.Split(key, ".")
	for _, part := range parts {
		if value.Kind() != reflect.Struct {
			return reflect.Value{}, fmt.Errorf("%s is not a table", key)
		}
		field, ok := findTOMLField(value, part)
		if !ok {
			return reflect.Value{}, fmt.Errorf("unknown configuration key %q", key)
		}
		value = field
	}
	return value, nil
}

func findTOMLField(value reflect.Value, name string) (reflect.Value, bool) {
	kind := value.Type()
	for index := 0; index < kind.NumField(); index++ {
		tag := kind.Field(index).Tag.Get("toml")
		if tag == "" || tag == "-" {
			continue
		}
		if strings.Split(tag, ",")[0] == name {
			return value.Field(index), true
		}
	}
	return reflect.Value{}, false
}

func setConfigField(cfg *config.Config, key, text string) (reflect.Value, error) {
	value, err := configFieldValue(cfg, key)
	if err != nil {
		return reflect.Value{}, err
	}
	if !value.CanSet() {
		return reflect.Value{}, fmt.Errorf("%s cannot be changed", key)
	}
	switch value.Kind() {
	case reflect.String:
		value.SetString(text)
	case reflect.Bool:
		parsed, err := strconv.ParseBool(text)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("%s needs a boolean", key)
		}
		value.SetBool(parsed)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		parsed, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("%s needs an integer", key)
		}
		value.SetInt(parsed)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		parsed, err := strconv.ParseUint(text, 10, 64)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("%s needs an unsigned integer", key)
		}
		value.SetUint(parsed)
	case reflect.Float32, reflect.Float64:
		parsed, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("%s needs a number", key)
		}
		value.SetFloat(parsed)
	case reflect.Slice:
		if value.Type().Elem().Kind() != reflect.String {
			return reflect.Value{}, fmt.Errorf("%s needs a TOML edit", key)
		}
		items := make([]string, 0)
		for _, item := range strings.Split(text, ",") {
			item = strings.TrimSpace(item)
			if item != "" {
				items = append(items, item)
			}
		}
		slice := reflect.MakeSlice(value.Type(), len(items), len(items))
		for index, item := range items {
			slice.Index(index).SetString(item)
		}
		value.Set(slice)
	default:
		return reflect.Value{}, fmt.Errorf("%s needs a TOML edit", key)
	}
	return value, nil
}

func printableValue(value reflect.Value) any {
	switch value.Kind() {
	case reflect.Slice:
		items := make([]string, value.Len())
		for index := 0; index < value.Len(); index++ {
			items[index] = fmt.Sprintf("%v", value.Index(index).Interface())
		}
		return items
	default:
		return value.Interface()
	}
}

// ---------------------------------------------------------------------------
// completion

func (a *App) newCompletionCommand() *cobra.Command {
	command := &cobra.Command{
		Use:       "completion [bash|zsh|fish|powershell]",
		Short:     "Print a shell completion script",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		RunE: func(_ *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return a.root.GenBashCompletion(a.out)
			case "zsh":
				return a.root.GenZshCompletion(a.out)
			case "fish":
				return a.root.GenFishCompletion(a.out, true)
			case "powershell":
				return a.root.GenPowerShellCompletion(a.out)
			default:
				return usagef("unknown shell %q; use bash, zsh, fish, or powershell", args[0])
			}
		},
	}
	return command
}
