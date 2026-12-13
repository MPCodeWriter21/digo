package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/MPCodeWriter21/digo-tui/internal/analyzer"
	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
	"github.com/MPCodeWriter21/digo-tui/internal/info"
	"github.com/MPCodeWriter21/digo-tui/internal/special"
	"github.com/MPCodeWriter21/digo-tui/internal/trash"
)

func (a *App) newAnalysisCommands() []*cobra.Command {
	return []*cobra.Command{
		a.newOverviewCommand(),
		a.newStatsCommand(),
		a.newDupesCommand(),
		a.newTempCommand(),
		a.newSpecialCommand(),
		a.newSizeCommand(),
	}
}

// ---------------------------------------------------------------------------
// Shared payload types

type typeEntry struct {
	Extension   string  `json:"extension"`
	Files       int64   `json:"files"`
	Bytes       int64   `json:"bytes"`
	FilePercent float64 `json:"file_percent"`
	SizePercent float64 `json:"size_percent"`
}

func typeEntries(stats []analyzer.TypeStat) []typeEntry {
	entries := make([]typeEntry, 0, len(stats))
	for _, stat := range stats {
		entries = append(entries, typeEntry{
			Extension:   stat.Extension,
			Files:       stat.Count,
			Bytes:       stat.Bytes,
			FilePercent: roundPercent(stat.CountPercent),
			SizePercent: roundPercent(stat.SizePercent),
		})
	}
	return entries
}

func roundPercent(value float64) float64 {
	return float64(int64(value*100+0.5)) / 100
}

type fileEntry struct {
	Path       string `json:"path"`
	RelPath    string `json:"rel_path,omitempty"`
	Name       string `json:"name,omitempty"`
	Size       int64  `json:"size"`
	ModifiedAt string `json:"modified_at,omitempty"`
}

func fileEntryFromOverview(file analyzer.OverviewFile) fileEntry {
	return fileEntry{
		Path:       file.Path,
		RelPath:    file.RelPath,
		Name:       file.Name,
		Size:       file.Size,
		ModifiedAt: formatTime(file.ModTime),
	}
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

type duplicateSummary struct {
	Strategy string `json:"strategy"`
	Groups   int    `json:"groups"`
	Files    int64  `json:"files"`
	Bytes    int64  `json:"bytes"`
	Wasted   int64  `json:"wasted"`
}

type tempSummary struct {
	Items            int64 `json:"items"`
	Bytes            int64 `json:"bytes"`
	Groups           int   `json:"groups"`
	Patterns         int64 `json:"patterns"`
	EmptyFiles       int64 `json:"empty_files"`
	EmptyDirectories int64 `json:"empty_directories"`
	BrokenSymlinks   int64 `json:"broken_symlinks"`
}

type specialEntry struct {
	Path    string `json:"path"`
	RelPath string `json:"rel_path,omitempty"`
	Kind    string `json:"kind"`
	Label   string `json:"label"`
	Bytes   int64  `json:"bytes"`
}

type selectedEntry = SelectedItem

// ---------------------------------------------------------------------------
// Emit and issue helpers

func issuesFromPathErrors(pathErrors []analyzer.PathError) []schema.Issue {
	issues := make([]schema.Issue, 0, len(pathErrors))
	for _, pathError := range pathErrors {
		issues = append(issues, schema.Issue{
			Op:      pathError.Op,
			Path:    pathError.Path,
			Message: pathError.Error(),
		})
	}
	return issues
}

// finish emits the JSON envelope when requested, prints warnings outside JSON
// mode, and maps unreadable paths to a partial exit code.
func (a *App) finish(command, root string, payload any, pathErrors []analyzer.PathError) error {
	return a.finishIssues(command, root, payload, issuesFromPathErrors(pathErrors))
}

// finishIssues is finish for commands that build issues directly.
func (a *App) finishIssues(command, root string, payload any, issues []schema.Issue) error {
	if a.flags.JSON {
		if err := a.printer.Emit(command, root, payload, issues); err != nil {
			return err
		}
	} else {
		for _, issue := range issues {
			a.printer.Notice("warning: %s", issue.Message)
		}
	}
	if len(issues) > 0 {
		return &ExitError{
			Code:     ExitPartial,
			Err:      fmt.Errorf("%d path(s) could not be read", len(issues)),
			Reported: true,
		}
	}
	return nil
}

func keepPolicy(cmd *cobra.Command, value string) (KeepPolicy, error) {
	if !changed(cmd, "keep") || strings.TrimSpace(value) == "" {
		return "", nil
	}
	policy, err := ParseKeepPolicy(value)
	if err != nil {
		return "", usagef("%v", err)
	}
	return policy, nil
}

// ---------------------------------------------------------------------------
// overview

type overviewData struct {
	Files        int64            `json:"files"`
	Directories  int64            `json:"directories"`
	Bytes        int64            `json:"bytes"`
	DurationMS   int64            `json:"duration_ms"`
	Types        []typeEntry      `json:"types"`
	TypeTotal    int              `json:"type_total"`
	Largest      []fileEntry      `json:"largest"`
	Duplicates   duplicateSummary `json:"duplicates"`
	Temp         tempSummary      `json:"temp"`
	EmptyFiles   int64            `json:"empty_files"`
	EmptyDirs    int64            `json:"empty_directories"`
	BrokenLinks  int64            `json:"broken_symlinks"`
	Specials     []specialEntry   `json:"specials"`
	SpecialTotal int              `json:"special_total"`
}

func (a *App) newOverviewCommand() *cobra.Command {
	var (
		dup  duplicateFlags
		temp tempFlags
		top  int
	)
	command := &cobra.Command{
		Use:   "overview [path]",
		Short: "Summarise files, types, duplicates, temp files, and special directories",
		Args:  maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := a.pathArgument("overview", args)
			if err != nil {
				return err
			}
			rt, err := a.ResolveDirectory(cmd, path)
			if err != nil {
				return err
			}
			dupOptions, rules, label, err := a.duplicateOptions(cmd, rt, &dup)
			if err != nil {
				return err
			}
			tempOptions := a.tempOptions(cmd, rt, &temp)

			topN := rt.Config.Analysis.OverviewTop
			if changed(cmd, "top") {
				topN = top
			}
			if topN < 0 {
				return usagef("--top must be zero or greater")
			}

			options := analyzer.OverviewOptions{
				Root:                      rt.Root,
				MaxDepth:                  rt.MaxDepth,
				Workers:                   rt.Workers,
				Filters:                   rt.Filters,
				MinFileSize:               rt.MinFileSize,
				MaxFileSize:               rt.MaxFileSize,
				ModifiedAfter:             rt.ModifiedAfter,
				ModifiedBefore:            rt.ModifiedBefore,
				FollowSymlinks:            rt.FollowSymlinks,
				TopN:                      topN,
				Rules:                     rules,
				Strategy:                  dupOptions.Strategy,
				SampleSize:                dupOptions.SampleSize,
				MinSize:                   dupOptions.MinSize,
				FuzzyThreshold:            dupOptions.FuzzyThreshold,
				MediaTokens:               dupOptions.MediaTokens,
				MediaRequireSameExtension: dupOptions.MediaRequireSameExtension,
				UseBuiltinTempPatterns:    tempOptions.UseBuiltinPatterns,
				TempPatterns:              tempOptions.Patterns,
			}
			if a.printer.ProgressEnabled() {
				options.Progress = func(progress analyzer.OverviewProgress) {
					a.printer.Progress("overview %s: %d files, %d errors", progress.Phase, progress.Files, progress.Errors)
				}
				defer a.printer.ProgressDone()
			}

			result, err := analyzer.AnalyzeOverview(cmd.Context(), options)
			if err != nil {
				return runtimef("%v", err)
			}

			data := overviewData{
				Files:       result.Files,
				Directories: result.Directories,
				Bytes:       result.Bytes,
				DurationMS:  result.Duration.Milliseconds(),
				Types:       typeEntries(result.Types),
				TypeTotal:   result.TypeTotal,
				Largest:     make([]fileEntry, 0, len(result.Largest)),
				Duplicates: duplicateSummary{
					Strategy: label,
					Groups:   result.Duplicates.Groups,
					Files:    result.Duplicates.Files,
					Bytes:    result.Duplicates.Bytes,
					Wasted:   result.Duplicates.Wasted,
				},
				Temp: tempSummary{
					Items:            result.Temp.Items,
					Bytes:            result.Temp.Bytes,
					Groups:           result.Temp.Groups,
					Patterns:         result.Temp.Patterns,
					EmptyFiles:       result.Temp.Empty,
					EmptyDirectories: result.Temp.Dirs,
					BrokenSymlinks:   result.Temp.Broken,
				},
				EmptyFiles:   result.EmptyFiles,
				EmptyDirs:    result.EmptyDirs,
				BrokenLinks:  result.BrokenLinks,
				SpecialTotal: result.SpecialTotal,
			}
			for _, largest := range result.Largest {
				data.Largest = append(data.Largest, fileEntryFromOverview(largest))
			}
			data.Specials = specialEntries(result.Specials)

			a.printOverview(data)
			return a.finish("overview", rt.Root, data, result.Errors)
		},
	}
	dup.bind(command.Flags())
	temp.bind(command.Flags())
	command.Flags().IntVar(&top, "top", 0, "show this many types, largest files, and special directories")
	return command
}

func specialEntries(specials []analyzer.OverviewSpecial) []specialEntry {
	entries := make([]specialEntry, 0, len(specials))
	for _, item := range specials {
		entries = append(entries, specialEntry{
			Path:    item.Path,
			RelPath: item.RelPath,
			Kind:    string(item.Kind),
			Label:   item.Kind.Label(),
			Bytes:   item.Bytes,
		})
	}
	return entries
}

func (a *App) printOverview(data overviewData) {
	if a.flags.JSON {
		return
	}
	a.printer.Summary("%s: %d files, %d directories, %s in %s",
		"overview", data.Files, data.Directories, info.FormatSize(data.Bytes), formatDurationMS(data.DurationMS))
	if len(data.Types) > 0 {
		rows := make([][]string, 0, len(data.Types))
		for _, entry := range data.Types {
			rows = append(rows, []string{entry.Extension, formatCount(entry.Files), info.FormatSize(entry.Bytes), formatPercent(entry.SizePercent)})
		}
		a.printer.Summary("")
		a.printer.Summary("File types")
		_ = a.printer.Table([]string{"Extension", "Files", "Size", "Size %"}, rows)
	}
	if len(data.Largest) > 0 {
		rows := make([][]string, 0, len(data.Largest))
		for _, entry := range data.Largest {
			rows = append(rows, []string{info.FormatSize(entry.Size), entry.RelPath})
		}
		a.printer.Summary("")
		a.printer.Summary("Largest files")
		_ = a.printer.Table([]string{"Size", "Path"}, rows)
	}
	a.printer.Summary("")
	if data.Duplicates.Groups == 0 {
		a.printer.Notice("no duplicate groups found")
	} else {
		a.printer.Summary("Duplicates (%s): %d groups, %d files, %s wasted",
			data.Duplicates.Strategy, data.Duplicates.Groups, data.Duplicates.Files, info.FormatSize(data.Duplicates.Wasted))
	}
	if data.Temp.Items == 0 {
		a.printer.Notice("no temp or useless files found")
	} else {
		a.printer.Summary("Temp: %d items, %s", data.Temp.Items, info.FormatSize(data.Temp.Bytes))
	}
	if len(data.Specials) > 0 {
		rows := make([][]string, 0, len(data.Specials))
		for _, entry := range data.Specials {
			rows = append(rows, []string{entry.Label, info.FormatSize(entry.Bytes), entry.RelPath})
		}
		a.printer.Summary("")
		a.printer.Summary("Special directories")
		_ = a.printer.Table([]string{"Kind", "Size", "Path"}, rows)
	}
}

// ---------------------------------------------------------------------------
// stats

type statsData struct {
	Files int64       `json:"files"`
	Bytes int64       `json:"bytes"`
	Types []typeEntry `json:"types"`
	Sort  string      `json:"sort"`
}

func (a *App) newStatsCommand() *cobra.Command {
	var order string
	command := &cobra.Command{
		Use:   "stats [path]",
		Short: "Show file-type percentages by count and size",
		Args:  maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := a.pathArgument("stats", args)
			if err != nil {
				return err
			}
			rt, err := a.ResolveDirectory(cmd, path)
			if err != nil {
				return err
			}
			sortOrder, err := parseStatsSort(order)
			if err != nil {
				return err
			}

			options := analyzer.Options{
				Root:           rt.Root,
				Workers:        rt.Workers,
				MaxDepth:       rt.MaxDepth,
				Filters:        rt.Filters,
				MinFileSize:    rt.MinFileSize,
				MaxFileSize:    rt.MaxFileSize,
				ModifiedAfter:  rt.ModifiedAfter,
				ModifiedBefore: rt.ModifiedBefore,
				FollowSymlinks: rt.FollowSymlinks,
			}
			if a.printer.ProgressEnabled() {
				options.Progress = func(progress analyzer.Progress) {
					a.printer.Progress("stats: %d files, %s", progress.Files, info.FormatSize(progress.Bytes))
				}
				defer a.printer.ProgressDone()
			}

			result, err := analyzer.AnalyzeTypes(cmd.Context(), options)
			if err != nil {
				return runtimef("%v", err)
			}
			sortTypeStats(result.Types, sortOrder)

			data := statsData{
				Files: result.TotalFiles,
				Bytes: result.TotalBytes,
				Types: typeEntries(result.Types),
				Sort:  sortOrder,
			}
			if !a.flags.JSON {
				if len(data.Types) == 0 {
					a.printer.Notice("no files found")
				} else {
					rows := make([][]string, 0, len(data.Types))
					for _, entry := range data.Types {
						rows = append(rows, []string{
							entry.Extension,
							formatCount(entry.Files),
							info.FormatSize(entry.Bytes),
							formatPercent(entry.FilePercent),
							formatPercent(entry.SizePercent),
						})
					}
					_ = a.printer.Table([]string{"Extension", "Files", "Size", "Count %", "Size %"}, rows)
				}
				a.printer.Summary("%d files, %s", data.Files, info.FormatSize(data.Bytes))
			}
			return a.finish("stats", rt.Root, data, result.Errors)
		},
	}
	command.Flags().StringVar(&order, "sort", "size", "sort by size, count, or name")
	return command
}

func parseStatsSort(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "size":
		return "size", nil
	case "count":
		return "count", nil
	case "name", "extension":
		return "name", nil
	default:
		return "", usagef("--sort must be size, count, or name")
	}
}

func sortTypeStats(stats []analyzer.TypeStat, order string) {
	sort.SliceStable(stats, func(i, j int) bool {
		switch order {
		case "count":
			if stats[i].Count != stats[j].Count {
				return stats[i].Count > stats[j].Count
			}
			if stats[i].Bytes != stats[j].Bytes {
				return stats[i].Bytes > stats[j].Bytes
			}
		case "name":
			return stats[i].Extension < stats[j].Extension
		default:
			if stats[i].Bytes != stats[j].Bytes {
				return stats[i].Bytes > stats[j].Bytes
			}
			if stats[i].Count != stats[j].Count {
				return stats[i].Count > stats[j].Count
			}
		}
		return stats[i].Extension < stats[j].Extension
	})
}

// ---------------------------------------------------------------------------
// dupes

type duplicateGroupData struct {
	Kind       string      `json:"kind"`
	Size       int64       `json:"size"`
	Wasted     int64       `json:"wasted"`
	Similarity float64     `json:"similarity,omitempty"`
	Files      []fileEntry `json:"files"`
}

type directoryCopyData struct {
	Path        string `json:"path"`
	RelPath     string `json:"rel_path,omitempty"`
	Size        int64  `json:"size"`
	Files       int    `json:"files"`
	Directories int    `json:"directories"`
	Symlinks    int    `json:"symlinks"`
	ModifiedAt  string `json:"modified_at,omitempty"`
}

type directoryGroupData struct {
	Size        int64               `json:"size"`
	Wasted      int64               `json:"wasted"`
	Files       int                 `json:"files"`
	Directories int                 `json:"directories"`
	Symlinks    int                 `json:"symlinks"`
	Copies      []directoryCopyData `json:"copies"`
}

type dupesData struct {
	Strategy        string               `json:"strategy"`
	Rules           string               `json:"rules,omitempty"`
	Files           int64                `json:"files"`
	Candidates      int64                `json:"candidates"`
	CandidateBytes  int64                `json:"candidate_bytes"`
	Groups          []duplicateGroupData `json:"groups"`
	FuzzyGroups     []duplicateGroupData `json:"fuzzy_groups"`
	DirectoryGroups []directoryGroupData `json:"directory_groups"`
	GroupCount      int                  `json:"group_count"`
	Wasted          int64                `json:"wasted"`
	Keep            string               `json:"keep,omitempty"`
	Selected        []selectedEntry      `json:"selected"`
	Applied         bool                 `json:"applied"`
	DeleteMode      string               `json:"delete_mode,omitempty"`
	Removed         int                  `json:"removed"`
}

func (a *App) newDupesCommand() *cobra.Command {
	var (
		dup       duplicateFlags
		keep      string
		apply     bool
		dryRun    bool
		permanent bool
		yes       bool
	)
	command := &cobra.Command{
		Use:   "dupes [path]",
		Short: "Find duplicate files, directory trees, or both",
		Args:  maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if apply && !changed(cmd, "keep") {
				return usagef("dupes --apply needs --keep to choose which copies stay")
			}
			if err := a.confirmDeletion("dupes --apply", permanent, yes, dryRun || !apply); err != nil {
				return err
			}
			path, err := a.pathArgument("dupes", args)
			if err != nil {
				return err
			}
			rt, err := a.ResolveDirectory(cmd, path)
			if err != nil {
				return err
			}
			options, rules, label, err := a.duplicateOptions(cmd, rt, &dup)
			if err != nil {
				return err
			}
			options.MaxSize = rt.MaxFileSize
			options.ModifiedAfter = rt.ModifiedAfter
			options.ModifiedBefore = rt.ModifiedBefore
			options.FollowSymlinks = rt.FollowSymlinks
			if options.MinSize < rt.MinFileSize {
				options.MinSize = rt.MinFileSize
			}
			policy, err := keepPolicy(cmd, keep)
			if err != nil {
				return err
			}

			if a.printer.ProgressEnabled() {
				options.Progress = func(progress analyzer.DuplicateProgress) {
					a.printer.Progress("dupes %s: %d candidates, %d groups, %d errors",
						progress.Phase, progress.Candidates, progress.Groups, progress.Errors)
				}
				defer a.printer.ProgressDone()
			}

			result, err := analyzer.FindDuplicates(cmd.Context(), options)
			if err != nil {
				return runtimef("%v", err)
			}
			data := duplicateData(result, label, rules, policy)
			issues := issuesFromPathErrors(result.Errors)

			if apply && len(data.Selected) > 0 {
				mode := trash.ModeTrash
				if permanent {
					mode = trash.ModePermanent
				}
				data.DeleteMode = mode.String()
				if dryRun {
					a.printer.Notice("dry run: %d copies would be removed", len(data.Selected))
				} else {
					paths := make([]string, 0, len(data.Selected))
					for _, item := range data.Selected {
						paths = append(paths, item.Path)
					}
					deleteResult, deleteErr := trash.Delete(cmd.Context(), paths, mode)
					if deleteErr != nil {
						return runtimef("%v", deleteErr)
					}
					data.Applied = true
					data.Removed = len(deleteResult.Succeeded)
					for _, failure := range deleteResult.Failed {
						issues = append(issues, schema.Issue{
							Op: "delete", Path: failure.Path, Message: failure.Err.Error(),
						})
					}
				}
			}

			a.printDupes(data)
			return a.finishIssues("dupes", rt.Root, data, issues)
		},
	}
	dup.bind(command.Flags())
	command.Flags().StringVar(&keep, "keep", "", "select which copies to keep: newest, oldest, first, last, shortest, longest, shortest-name, longest-name")
	command.Flags().BoolVar(&apply, "apply", false, "remove the copies selected by --keep")
	command.Flags().BoolVar(&dryRun, "dry-run", false, "with --apply, print the plan without removing anything")
	command.Flags().BoolVar(&permanent, "permanent", false, "delete permanently instead of moving to the trash")
	command.Flags().BoolVarP(&yes, "yes", "y", false, "confirm deletion without a terminal")
	return command
}

func duplicateData(result analyzer.DuplicateResult, label string, rules analyzer.DuplicateRules, policy KeepPolicy) dupesData {
	data := dupesData{
		Strategy:        label,
		Files:           result.Files,
		Candidates:      result.Candidates,
		CandidateBytes:  result.Bytes,
		Groups:          make([]duplicateGroupData, 0, len(result.Groups)),
		FuzzyGroups:     make([]duplicateGroupData, 0, len(result.FuzzyGroups)),
		DirectoryGroups: make([]directoryGroupData, 0, len(result.DirectoryGroups)),
		Selected:        []selectedEntry{},
	}
	if !rules.Empty() {
		data.Rules = rules.String()
	}
	for _, group := range result.Groups {
		data.Groups = append(data.Groups, duplicateGroup(group, "files"))
	}
	for _, group := range result.FuzzyGroups {
		data.FuzzyGroups = append(data.FuzzyGroups, duplicateGroup(group, "fuzzy"))
	}
	for _, group := range result.DirectoryGroups {
		converted := directoryGroupData{
			Size:        group.Size,
			Wasted:      group.Wasted,
			Files:       group.Files,
			Directories: group.Directories,
			Symlinks:    group.Symlinks,
			Copies:      make([]directoryCopyData, 0, len(group.Copies)),
		}
		for _, copy := range group.Copies {
			converted.Copies = append(converted.Copies, directoryCopyData{
				Path:        copy.Path,
				RelPath:     copy.RelPath,
				Size:        copy.Size,
				Files:       copy.Files,
				Directories: copy.Directories,
				Symlinks:    copy.Symlinks,
				ModifiedAt:  formatTime(copy.ModTime),
			})
		}
		data.DirectoryGroups = append(data.DirectoryGroups, converted)
	}
	data.GroupCount = len(data.Groups) + len(data.FuzzyGroups) + len(data.DirectoryGroups)
	data.Wasted = result.Wasted() + result.DirectoryWasted()
	if policy != "" {
		data.Keep = string(policy)
		data.Selected = selectRemovals(result, policy)
	}
	return data
}

func duplicateGroup(group analyzer.DuplicateGroup, kind string) duplicateGroupData {
	converted := duplicateGroupData{
		Kind:       kind,
		Size:       group.Size,
		Wasted:     group.Wasted,
		Similarity: group.Similarity,
		Files:      make([]fileEntry, 0, len(group.Files)),
	}
	for _, file := range group.Files {
		converted.Files = append(converted.Files, fileEntry{
			Path:       file.Path,
			RelPath:    file.RelPath,
			Name:       file.Name,
			Size:       file.Size,
			ModifiedAt: formatTime(file.ModTime),
		})
	}
	return converted
}

func (a *App) printDupes(data dupesData) {
	if a.flags.JSON {
		return
	}
	if data.GroupCount == 0 {
		a.printer.Notice("no duplicates found")
		return
	}
	rows := make([][]string, 0)
	index := 0
	appendGroup := func(kind string, group duplicateGroupData) {
		index++
		similarity := ""
		if group.Similarity > 0 {
			similarity = fmt.Sprintf("%.2f", group.Similarity)
		}
		for fileIndex, file := range group.Files {
			column := ""
			if fileIndex == 0 {
				column = fmt.Sprintf("%d", index)
			}
			rows = append(rows, []string{kind, column, info.FormatSize(group.Size), info.FormatSize(group.Wasted), similarity, file.RelPath})
		}
	}
	for _, group := range data.Groups {
		appendGroup("files", group)
	}
	for _, group := range data.FuzzyGroups {
		appendGroup("fuzzy", group)
	}
	for _, group := range data.DirectoryGroups {
		index++
		for copyIndex, copy := range group.Copies {
			column := ""
			if copyIndex == 0 {
				column = fmt.Sprintf("%d", index)
			}
			rows = append(rows, []string{"dirs", column, info.FormatSize(group.Size), info.FormatSize(group.Wasted), "", copy.RelPath})
		}
	}
	_ = a.printer.Table([]string{"Kind", "Group", "Size", "Wasted", "Similarity", "Path"}, rows)
	a.printer.Summary("%d duplicate groups, %s wasted", data.GroupCount, info.FormatSize(data.Wasted))
	if data.Keep != "" {
		var selectedBytes int64
		for _, item := range data.Selected {
			selectedBytes += item.Size
		}
		if data.Applied {
			a.printer.Summary("Removed %d of %d selected copies via %s", data.Removed, len(data.Selected), data.DeleteMode)
		} else {
			a.printer.Summary("Keep %s would remove %d copies (%s)", data.Keep, len(data.Selected), info.FormatSize(selectedBytes))
		}
	}
}

// ---------------------------------------------------------------------------
// temp

type tempItemData struct {
	Path       string `json:"path"`
	RelPath    string `json:"rel_path,omitempty"`
	Name       string `json:"name,omitempty"`
	Size       int64  `json:"size"`
	Pattern    string `json:"pattern,omitempty"`
	Kind       string `json:"kind,omitempty"`
	Directory  bool   `json:"directory,omitempty"`
	ModifiedAt string `json:"modified_at,omitempty"`
}

type tempGroupData struct {
	Category string         `json:"category"`
	Label    string         `json:"label"`
	Items    []tempItemData `json:"items"`
	Bytes    int64          `json:"bytes"`
}

type tempData struct {
	Items  int64           `json:"items"`
	Bytes  int64           `json:"bytes"`
	Groups []tempGroupData `json:"groups"`
}

func (a *App) newTempCommand() *cobra.Command {
	var temp tempFlags
	command := &cobra.Command{
		Use:   "temp [path]",
		Short: "Find temp files, empty files and directories, and broken symlinks",
		Args:  maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := a.pathArgument("temp", args)
			if err != nil {
				return err
			}
			rt, err := a.ResolveDirectory(cmd, path)
			if err != nil {
				return err
			}
			options := a.tempOptions(cmd, rt, &temp)
			if a.printer.ProgressEnabled() {
				options.Progress = func(progress analyzer.TempProgress) {
					a.printer.Progress("temp: %d entries, %d errors", progress.Scanned, progress.Errors)
				}
				defer a.printer.ProgressDone()
			}

			result, err := analyzer.FindTempFiles(cmd.Context(), options)
			if err != nil {
				return runtimef("%v", err)
			}
			data := tempData{Items: result.Items, Bytes: result.Bytes, Groups: make([]tempGroupData, 0, len(result.Groups))}
			for _, group := range result.Groups {
				converted := tempGroupData{
					Category: string(group.Category),
					Label:    group.Category.Label(),
					Items:    make([]tempItemData, 0, len(group.Items)),
					Bytes:    group.Bytes,
				}
				for _, item := range group.Items {
					converted.Items = append(converted.Items, tempItemData{
						Path:       item.Path,
						RelPath:    item.RelPath,
						Name:       item.Name,
						Size:       item.Size,
						Pattern:    item.Pattern,
						Kind:       string(item.Kind),
						Directory:  item.IsDir,
						ModifiedAt: formatTime(item.ModTime),
					})
				}
				data.Groups = append(data.Groups, converted)
			}
			a.printTemp(data)
			return a.finish("temp", rt.Root, data, result.Errors)
		},
	}
	temp.bind(command.Flags())
	return command
}

func (a *App) printTemp(data tempData) {
	if a.flags.JSON {
		return
	}
	if data.Items == 0 {
		a.printer.Notice("no temp or useless files found")
		return
	}
	rows := make([][]string, 0)
	for _, group := range data.Groups {
		for _, item := range group.Items {
			path := item.RelPath
			if path == "" {
				path = item.Path
			}
			rows = append(rows, []string{group.Label, info.FormatSize(item.Size), item.Pattern, path})
		}
	}
	_ = a.printer.Table([]string{"Category", "Size", "Pattern", "Path"}, rows)
	a.printer.Summary("%d items, %s", data.Items, info.FormatSize(data.Bytes))
}

// ---------------------------------------------------------------------------
// special

type specialData struct {
	Total       int            `json:"total"`
	Bytes       int64          `json:"bytes"`
	Directories []specialEntry `json:"directories"`
}

func (a *App) newSpecialCommand() *cobra.Command {
	var top int
	command := &cobra.Command{
		Use:   "special [path]",
		Short: "Detect project, cache, and profile directories",
		Args:  maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := a.pathArgument("special", args)
			if err != nil {
				return err
			}
			rt, err := a.ResolveDirectory(cmd, path)
			if err != nil {
				return err
			}
			scan, err := a.scanTree(cmd.Context(), rt)
			if err != nil {
				return err
			}
			directories := make([]specialEntry, 0)
			for _, node := range scan.dirs {
				if node.relPath == "" {
					continue
				}
				kind := special.Detect(node.path)
				if kind == special.None {
					continue
				}
				directories = append(directories, specialEntry{
					Path:    node.path,
					RelPath: node.relPath,
					Kind:    string(kind),
					Label:   kind.Label(),
					Bytes:   node.bytes,
				})
			}
			sort.Slice(directories, func(i, j int) bool {
				if directories[i].Bytes != directories[j].Bytes {
					return directories[i].Bytes > directories[j].Bytes
				}
				return directories[i].Path < directories[j].Path
			})
			total := len(directories)
			if changed(cmd, "top") && top > 0 && len(directories) > top {
				directories = directories[:top]
			}
			var bytes int64
			for _, entry := range directories {
				bytes += entry.Bytes
			}
			data := specialData{Total: total, Bytes: bytes, Directories: directories}
			if !a.flags.JSON {
				if total == 0 {
					a.printer.Notice("no special directories found")
				} else {
					rows := make([][]string, 0, len(directories))
					for _, entry := range directories {
						rows = append(rows, []string{entry.Label, info.FormatSize(entry.Bytes), entry.RelPath})
					}
					_ = a.printer.Table([]string{"Kind", "Size", "Path"}, rows)
					a.printer.Summary("%d special directories, %s", total, info.FormatSize(bytes))
				}
			}
			return a.finish("special", rt.Root, data, scan.errors)
		},
	}
	command.Flags().IntVar(&top, "top", 0, "show this many directories")
	return command
}

// ---------------------------------------------------------------------------
// size

type sizeEntry struct {
	Path    string `json:"path"`
	RelPath string `json:"rel_path,omitempty"`
	Bytes   int64  `json:"bytes"`
	Files   int64  `json:"files"`
}

type sizeData struct {
	Total       int64       `json:"total"`
	Bytes       int64       `json:"bytes"`
	Directories []sizeEntry `json:"directories"`
}

func (a *App) newSizeCommand() *cobra.Command {
	var top int
	command := &cobra.Command{
		Use:   "size [path]",
		Short: "Show the total size of each directory",
		Args:  maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := a.pathArgument("size", args)
			if err != nil {
				return err
			}
			rt, err := a.ResolveDirectory(cmd, path)
			if err != nil {
				return err
			}
			scan, err := a.scanTree(cmd.Context(), rt)
			if err != nil {
				return err
			}
			directories := make([]sizeEntry, 0, len(scan.dirs))
			for _, node := range scan.dirs {
				if node.relPath == "" {
					continue
				}
				directories = append(directories, sizeEntry{
					Path:    node.path,
					RelPath: node.relPath,
					Bytes:   node.bytes,
					Files:   node.files,
				})
			}
			sort.Slice(directories, func(i, j int) bool {
				if directories[i].Bytes != directories[j].Bytes {
					return directories[i].Bytes > directories[j].Bytes
				}
				return directories[i].Path < directories[j].Path
			})
			if top < 0 {
				return usagef("--top must be zero or greater")
			}
			if top > 0 && len(directories) > top {
				directories = directories[:top]
			}
			data := sizeData{Total: int64(len(scan.dirs)), Bytes: scan.rootBytes, Directories: directories}
			if !a.flags.JSON {
				if len(directories) == 0 {
					a.printer.Notice("no directories found")
				} else {
					rows := make([][]string, 0, len(directories))
					for _, entry := range directories {
						rows = append(rows, []string{info.FormatSize(entry.Bytes), formatCount(entry.Files), entry.RelPath})
					}
					_ = a.printer.Table([]string{"Size", "Files", "Path"}, rows)
					a.printer.Summary("%d directories, %s", data.Total, info.FormatSize(data.Bytes))
				}
			}
			return a.finish("size", rt.Root, data, scan.errors)
		},
	}
	command.Flags().IntVar(&top, "top", 20, "show this many directories; zero shows all")
	return command
}

// ---------------------------------------------------------------------------
// Directory size accumulation

type treeNode struct {
	path    string
	relPath string
	depth   int
	bytes   int64
	files   int64
}

type treeScan struct {
	dirs      []*treeNode
	byRel     map[string]*treeNode
	rootBytes int64
	errors    []analyzer.PathError
}

// scanTree walks once and totals each directory subtree bottom-up.
func (a *App) scanTree(ctx context.Context, rt Runtime) (treeScan, error) {
	scan := treeScan{byRel: make(map[string]*treeNode)}
	options := analyzer.Options{
		Root:           rt.Root,
		Workers:        rt.Workers,
		MaxDepth:       rt.MaxDepth,
		Filters:        rt.Filters,
		MinFileSize:    rt.MinFileSize,
		MaxFileSize:    rt.MaxFileSize,
		ModifiedAfter:  rt.ModifiedAfter,
		ModifiedBefore: rt.ModifiedBefore,
		FollowSymlinks: rt.FollowSymlinks,
	}
	if a.printer.ProgressEnabled() {
		options.Progress = func(progress analyzer.Progress) {
			a.printer.Progress("size: %d entries, %s", progress.Entries, info.FormatSize(progress.Bytes))
		}
		defer a.printer.ProgressDone()
	}
	root := &treeNode{path: rt.Root, relPath: "", depth: 0}
	scan.byRel[""] = root
	options.Visit = func(entry analyzer.Entry) error {
		rel := normalizeRel(entry.RelPath)
		parentRel := normalizeRel(filepath.Dir(entry.RelPath))
		if entry.IsDir() {
			if _, ok := scan.byRel[rel]; !ok {
				node := &treeNode{path: entry.Path, relPath: rel, depth: relDepth(rel)}
				scan.byRel[rel] = node
			}
			return nil
		}
		if !entry.IsFile() {
			return nil
		}
		parent := scan.byRel[parentRel]
		if parent == nil {
			parent = root
		}
		parent.bytes += entry.Size
		parent.files++
		return nil
	}
	result, err := analyzer.Walk(ctx, options)
	if err != nil {
		return scan, runtimef("%v", err)
	}
	scan.errors = result.Errors

	keys := make([]string, 0, len(scan.byRel))
	for rel := range scan.byRel {
		keys = append(keys, rel)
	}
	sort.Slice(keys, func(i, j int) bool {
		return scan.byRel[keys[i]].depth > scan.byRel[keys[j]].depth
	})
	for _, rel := range keys {
		node := scan.byRel[rel]
		if rel == "" {
			continue
		}
		parent := scan.byRel[normalizeRel(filepath.Dir(rel))]
		if parent == nil {
			parent = root
		}
		parent.bytes += node.bytes
		parent.files += node.files
	}
	for _, node := range scan.byRel {
		if node.relPath == "" {
			continue
		}
		scan.dirs = append(scan.dirs, node)
	}
	scan.rootBytes = root.bytes
	return scan, nil
}

func normalizeRel(rel string) string {
	rel = filepath.Clean(rel)
	if rel == "." {
		return ""
	}
	return rel
}

func relDepth(rel string) int {
	if rel == "" {
		return 0
	}
	return strings.Count(filepath.ToSlash(rel), "/") + 1
}

// ---------------------------------------------------------------------------
// Formatting helpers

func formatCount(value int64) string {
	return strconv.FormatInt(value, 10)
}

func formatPercent(value float64) string {
	return fmt.Sprintf("%.1f%%", value)
}

func formatDurationMS(value int64) string {
	if value < 1000 {
		return fmt.Sprintf("%dms", value)
	}
	return fmt.Sprintf("%.1fs", float64(value)/1000)
}
