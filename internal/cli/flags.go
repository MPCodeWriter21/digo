package cli

import (
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/MPCodeWriter21/digo-tui/internal/units"
)

// GlobalFlags are the persistent flags shared by every CLI command.
type GlobalFlags struct {
	CLI            bool
	ConfigPath     string
	NoConfig       bool
	JSON           bool
	NoColor        bool
	Quiet          bool
	Progress       string
	MaxDepth       int
	Workers        int
	MinFileSize    int64
	MaxFileSize    int64
	ModifiedAfter  string
	ModifiedBefore string
	Includes       []string
	Excludes       []string
	IncludeExts    []string
	ExcludeExts    []string
	FollowLinks    bool
	Hidden         bool
	From           string
	Null           bool
}

func (g *GlobalFlags) bind(flags *pflag.FlagSet) {
	flags.BoolVarP(&g.CLI, "cli", "c", false, "run a scriptable command instead of the TUI")
	flags.StringVar(&g.ConfigPath, "config", "", "path to a TOML config file")
	flags.BoolVar(&g.NoConfig, "no-config", false, "ignore config files and use built-in defaults")
	flags.BoolVar(&g.JSON, "json", false, "print one versioned JSON document")
	flags.BoolVar(&g.NoColor, "no-color", false, "disable color")
	flags.BoolVar(&g.Quiet, "quiet", false, "suppress notices and progress")
	flags.StringVar(&g.Progress, "progress", "auto", "progress output: auto, on, or off")
	flags.IntVar(&g.MaxDepth, "depth", 0, "limit directory recursion; zero is unlimited")
	flags.IntVar(&g.Workers, "jobs", 0, "scan workers; zero uses one per CPU")
	flags.Var(newSizeValue(&g.MinFileSize), "min-file-size", "skip files smaller than this size")
	flags.Var(newSizeValue(&g.MaxFileSize), "max-file-size", "skip files larger than this size")
	flags.StringVar(&g.ModifiedAfter, "modified-after", "", "only include entries modified after this time")
	flags.StringVar(&g.ModifiedBefore, "modified-before", "", "only include entries modified before this time")
	flags.StringArrayVar(&g.Includes, "include", nil, "include glob; repeat for more patterns")
	flags.StringArrayVar(&g.Excludes, "exclude", nil, "exclude glob; repeat for more patterns")
	flags.StringSliceVar(&g.IncludeExts, "include-ext", nil, "include file extensions")
	flags.StringSliceVar(&g.ExcludeExts, "exclude-ext", nil, "exclude file extensions")
	flags.BoolVar(&g.FollowLinks, "follow-links", false, "follow symbolic links while scanning")
	flags.BoolVar(&g.Hidden, "hidden", false, "include hidden entries in listings")
	flags.StringVar(&g.From, "from", "", "read paths from a JSON envelope or file; - reads stdin")
	flags.BoolVar(&g.Null, "null", false, "read NUL-separated paths from stdin")
}

// sizeValue binds a human-readable byte size to an int64 flag.
type sizeValue struct {
	target *int64
}

func newSizeValue(target *int64) *sizeValue {
	return &sizeValue{target: target}
}

func (v *sizeValue) Set(value string) error {
	size, err := units.ParseSize(value)
	if err != nil {
		return err
	}
	*v.target = size
	return nil
}

func (v *sizeValue) String() string {
	if v == nil || v.target == nil {
		return "0"
	}
	return strconv.FormatInt(*v.target, 10)
}

func (v *sizeValue) Type() string { return "size" }

func normalizeExtensions(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			part = strings.ToLower(strings.TrimSpace(part))
			if part == "" {
				continue
			}
			if _, ok := seen[part]; ok {
				continue
			}
			seen[part] = struct{}{}
			out = append(out, part)
		}
	}
	return out
}

func changed(cmd *cobra.Command, name string) bool {
	if cmd == nil {
		return false
	}
	flag := cmd.Flags().Lookup(name)
	return flag != nil && flag.Changed
}
