package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/MPCodeWriter21/digo-tui/internal/config"
	"github.com/MPCodeWriter21/digo-tui/internal/filters"
	"github.com/MPCodeWriter21/digo-tui/internal/platform"
)

// Runtime is the resolved configuration and scan defaults shared by commands.
type Runtime struct {
	Root           string
	Config         config.Config
	Location       config.Location
	Filters        filters.Set
	MaxDepth       int
	Workers        int
	MinFileSize    int64
	MaxFileSize    int64
	ModifiedAfter  time.Time
	ModifiedBefore time.Time
	FollowSymlinks bool
	Hidden         bool
}

// ResolveDirectory expands path, loads configuration, applies explicit flags,
// and validates the result. path may be empty for the working directory.
func (a *App) ResolveDirectory(cmd *cobra.Command, path string) (Runtime, error) {
	var runtime Runtime

	expanded, err := platform.ExpandPath(path)
	if err != nil {
		return runtime, usagef("resolve path: %v", err)
	}
	info, err := os.Stat(expanded)
	if err != nil {
		return runtime, runtimef("path %s: %v", expanded, err)
	}
	if !info.IsDir() {
		return runtime, usagef("path %s is not a directory", expanded)
	}
	root, err := filepath.Abs(expanded)
	if err != nil {
		return runtime, runtimef("resolve path: %v", err)
	}
	root = filepath.Clean(root)

	if a.flags.NoConfig && a.flags.ConfigPath != "" {
		return runtime, usagef("--config and --no-config cannot be combined")
	}

	cfg := config.Defaults()
	location := config.Location{}
	if !a.flags.NoConfig {
		location, err = (config.Locator{}).Resolve(root, a.flags.ConfigPath)
		if err != nil {
			return runtime, runtimef("resolve config: %v", err)
		}
		if a.flags.ConfigPath != "" && !location.Found {
			return runtime, usagef("config file %s not found", location.WritePath)
		}
		cfg, err = config.Load(location.ReadPath)
		if err != nil {
			return runtime, runtimef("%v", err)
		}
	}
	if err := cfg.Validate(); err != nil {
		return runtime, runtimef("invalid config %s: %v", location.WritePath, err)
	}

	if err := a.validateGlobals(); err != nil {
		return runtime, err
	}
	if cmd != nil {
		if changed(cmd, "depth") {
			cfg.Analysis.MaxDepth = a.flags.MaxDepth
		}
		if changed(cmd, "jobs") {
			cfg.Analysis.Workers = a.flags.Workers
		}
	}
	if cfg.Analysis.MaxDepth < 0 {
		return runtime, usagef("--depth must be zero or greater")
	}
	if cfg.Analysis.Workers < 0 {
		return runtime, usagef("--jobs must be zero or greater")
	}

	filterSet, err := a.buildFilters(cmd, cfg)
	if err != nil {
		return runtime, err
	}

	after, err := parseTimeFlag(a.flags.ModifiedAfter)
	if err != nil {
		return runtime, usagef("--modified-after: %v", err)
	}
	before, err := parseTimeFlag(a.flags.ModifiedBefore)
	if err != nil {
		return runtime, usagef("--modified-before: %v", err)
	}
	if !after.IsZero() && !before.IsZero() && !after.Before(before) {
		return runtime, usagef("--modified-after must be before --modified-before")
	}
	if a.flags.MaxFileSize > 0 && a.flags.MinFileSize > a.flags.MaxFileSize {
		return runtime, usagef("--min-file-size must not exceed --max-file-size")
	}

	return Runtime{
		Root:           root,
		Config:         cfg,
		Location:       location,
		Filters:        filterSet,
		MaxDepth:       cfg.Analysis.MaxDepth,
		Workers:        cfg.Analysis.Workers,
		MinFileSize:    a.flags.MinFileSize,
		MaxFileSize:    a.flags.MaxFileSize,
		ModifiedAfter:  after,
		ModifiedBefore: before,
		FollowSymlinks: a.flags.FollowLinks,
		Hidden:         a.flags.Hidden || cfg.UI.ShowHidden,
	}, nil
}

func (a *App) validateGlobals() error {
	switch strings.ToLower(strings.TrimSpace(a.flags.Progress)) {
	case "", "auto", "on", "off":
	default:
		return usagef("--progress must be auto, on, or off")
	}
	if a.flags.MaxDepth < 0 {
		return usagef("--depth must be zero or greater")
	}
	if a.flags.Workers < 0 {
		return usagef("--jobs must be zero or greater")
	}
	if a.flags.MinFileSize < 0 || a.flags.MaxFileSize < 0 {
		return usagef("file size flags must be zero or greater")
	}
	if a.flags.From != "" && a.flags.Null {
		return usagef("--from and --null cannot be combined")
	}
	return nil
}

func (a *App) buildFilters(cmd *cobra.Command, cfg config.Config) (filters.Set, error) {
	set, err := cfg.Filters.Build()
	if err != nil {
		return filters.Set{}, runtimef("invalid filters: %v", err)
	}

	includesChanged := changed(cmd, "include") || changed(cmd, "include-ext")
	if includesChanged {
		set.Includes = make([]filters.Rule, 0, len(a.flags.Includes)+1)
		for _, pattern := range a.flags.Includes {
			pattern = strings.TrimSpace(pattern)
			if pattern == "" {
				continue
			}
			set.Includes = append(set.Includes, filters.Rule{Pattern: pattern})
		}
		if extensions := normalizeExtensions(a.flags.IncludeExts); len(extensions) > 0 {
			set.Includes = append(set.Includes, filters.Rule{Extensions: extensions})
		}
	}

	excludesChanged := changed(cmd, "exclude") || changed(cmd, "exclude-ext")
	if excludesChanged {
		set.Excludes = make([]filters.Rule, 0, len(a.flags.Excludes)+1)
		for _, pattern := range a.flags.Excludes {
			pattern = strings.TrimSpace(pattern)
			if pattern == "" {
				continue
			}
			set.Excludes = append(set.Excludes, filters.Rule{Pattern: pattern})
		}
		if extensions := normalizeExtensions(a.flags.ExcludeExts); len(extensions) > 0 {
			set.Excludes = append(set.Excludes, filters.Rule{Extensions: extensions})
		}
	}

	set, err = filters.New(set.Includes, set.Excludes, set.CaseInsensitive)
	if err != nil {
		return filters.Set{}, usagef("invalid filters: %v", err)
	}
	return set, nil
}

func parseTimeFlag(value string) (time.Time, error) {
	text := strings.TrimSpace(value)
	if text == "" {
		return time.Time{}, nil
	}
	if parsed, err := time.Parse(time.RFC3339, text); err == nil {
		return parsed, nil
	}
	layouts := []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid time %q; use RFC3339 or YYYY-MM-DD", value)
}
