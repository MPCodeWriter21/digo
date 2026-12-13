package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MPCodeWriter21/digo-tui/internal/explorer"
	"github.com/MPCodeWriter21/digo-tui/internal/filters"
	"github.com/MPCodeWriter21/digo-tui/internal/info"
	"github.com/MPCodeWriter21/digo-tui/internal/search"
)

func (a *App) newListingCommands() []*cobra.Command {
	return []*cobra.Command{
		a.newListCommand(),
		a.newTreeCommand(),
		a.newSearchCommand(),
	}
}

// ---------------------------------------------------------------------------
// ls

type listEntry struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	RelPath    string `json:"rel_path,omitempty"`
	Type       string `json:"type"`
	Kind       string `json:"kind,omitempty"`
	Size       int64  `json:"size"`
	Mode       string `json:"mode"`
	ModifiedAt string `json:"modified_at,omitempty"`
	Directory  bool   `json:"directory"`
	Symlink    bool   `json:"symlink,omitempty"`
	Broken     bool   `json:"broken,omitempty"`
}

type listData struct {
	Entries []listEntry `json:"entries"`
}

func (a *App) newListCommand() *cobra.Command {
	var (
		long      bool
		order     string
		reverse   bool
		dirsFirst bool
	)
	command := &cobra.Command{
		Use:   "ls [path]",
		Short: "List one directory",
		Args:  maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := a.pathArgument("ls", args)
			if err != nil {
				return err
			}
			rt, err := a.ResolveDirectory(cmd, path)
			if err != nil {
				return err
			}
			field, err := parseSortField(order)
			if err != nil {
				return err
			}
			entries, err := explorer.ReadDir(rt.Root, rt.Hidden)
			if err != nil {
				return runtimef("%v", err)
			}
			entries = a.filterListing(rt, entries)
			explorer.SortFull(entries, field, reverse, dirsFirst, nil)

			data := listData{Entries: make([]listEntry, 0, len(entries))}
			for _, entry := range entries {
				relative, _ := filepath.Rel(rt.Root, entry.Path)
				data.Entries = append(data.Entries, listEntry{
					Name:       entry.Name,
					Path:       entry.Path,
					RelPath:    filepath.ToSlash(relative),
					Type:       explorer.TypeLabel(entry),
					Kind:       string(entry.Kind),
					Size:       entry.Size,
					Mode:       entry.Mode.String(),
					ModifiedAt: formatTime(entry.ModTime),
					Directory:  entry.IsDir,
					Symlink:    entry.IsSymlink,
					Broken:     entry.Broken,
				})
			}

			if !a.flags.JSON {
				if len(data.Entries) == 0 {
					a.printer.Notice("no entries")
				} else if long {
					rows := make([][]string, 0, len(data.Entries))
					for _, entry := range data.Entries {
						name := entry.Name
						if entry.Directory {
							name += "/"
						}
						rows = append(rows, []string{entry.Mode, info.FormatSize(entry.Size), entry.ModifiedAt, entry.Type, name})
					}
					_ = a.printer.Table([]string{"Mode", "Size", "Modified", "Type", "Name"}, rows)
				} else {
					for _, entry := range data.Entries {
						name := entry.Name
						if entry.Directory {
							name += "/"
						}
						a.printer.Summary("%s", name)
					}
				}
			}
			return a.emitJSON("ls", "", data)
		},
	}
	command.Flags().BoolVarP(&long, "long", "l", false, "show mode, size, and modification time")
	command.Flags().StringVar(&order, "sort", "name", "sort by name, size, modified, or type")
	command.Flags().BoolVarP(&reverse, "reverse", "r", false, "reverse the order inside each group")
	command.Flags().BoolVar(&dirsFirst, "dirs-first", true, "list directories before files")
	return command
}

func parseSortField(value string) (explorer.SortField, error) {
	field := explorer.SortField(strings.ToLower(strings.TrimSpace(value)))
	if !field.Valid() {
		return "", usagef("--sort must be name, size, modified, or type")
	}
	return field, nil
}

func (a *App) filterListing(rt Runtime, entries []explorer.Entry) []explorer.Entry {
	kept := entries[:0]
	for _, entry := range entries {
		relative, _ := filepath.Rel(rt.Root, entry.Path)
		target := filters.Target{
			Path:    entry.Path,
			RelPath: relative,
			Size:    entry.Size,
			ModTime: entry.ModTime,
			IsDir:   entry.IsDir,
		}
		if !rt.Filters.Allows(target) {
			continue
		}
		kept = append(kept, entry)
	}
	return kept
}

func (a *App) emitJSON(command, root string, data any) error {
	if !a.flags.JSON {
		return nil
	}
	return a.printer.Emit(command, root, data, nil)
}

// ---------------------------------------------------------------------------
// tree

type treeEntry struct {
	Depth     int    `json:"depth"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	RelPath   string `json:"rel_path"`
	Type      string `json:"type"`
	Directory bool   `json:"directory"`
	Symlink   bool   `json:"symlink,omitempty"`
	Broken    bool   `json:"broken,omitempty"`
	Last      bool   `json:"last,omitempty"`
}

type treeData struct {
	Entries []treeEntry `json:"entries"`
	Total   int         `json:"total"`
}

func (a *App) newTreeCommand() *cobra.Command {
	var directoriesOnly bool
	command := &cobra.Command{
		Use:   "tree [path]",
		Short: "Print a recursive directory tree",
		Args:  maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := a.pathArgument("tree", args)
			if err != nil {
				return err
			}
			rt, err := a.ResolveDirectory(cmd, path)
			if err != nil {
				return err
			}
			data := treeData{}
			rootName := filepath.Base(rt.Root)
			if rootName == "" {
				rootName = rt.Root
			}
			data.Entries = append(data.Entries, treeEntry{
				Depth: 0, Name: rootName, Path: rt.Root, Type: "dir", Directory: true,
			})
			if err := a.walkTree(cmd.Context(), rt, rt.Root, 1, directoriesOnly, &data.Entries); err != nil {
				return err
			}
			data.Total = len(data.Entries) - 1

			if !a.flags.JSON {
				if data.Total == 0 {
					a.printer.Notice("no entries")
				} else {
					lasts := make([]bool, 0, 16)
					for _, entry := range data.Entries {
						if entry.Depth == 0 {
							a.printer.Summary("%s/", entry.Name)
							continue
						}
						for len(lasts) <= entry.Depth {
							lasts = append(lasts, false)
						}
						lasts[entry.Depth] = entry.Last
						prefix := ""
						for level := 1; level < entry.Depth; level++ {
							if lasts[level] {
								prefix += "   "
							} else {
								prefix += "│  "
							}
						}
						connector := "├─ "
						if entry.Last {
							connector = "└─ "
						}
						name := entry.Name
						if entry.Directory {
							name += "/"
						}
						a.printer.Summary("%s%s%s", prefix, connector, name)
					}
				}
			}
			return a.emitJSON("tree", rt.Root, data)
		},
	}
	command.Flags().BoolVarP(&directoriesOnly, "directories", "d", false, "show directories only")
	return command
}

func (a *App) walkTree(ctx context.Context, rt Runtime, dir string, depth int, directoriesOnly bool, out *[]treeEntry) error {
	if err := ctx.Err(); err != nil {
		return runtimef("interrupted")
	}
	if rt.MaxDepth > 0 && depth > rt.MaxDepth {
		return nil
	}
	entries, err := explorer.ReadDir(dir, rt.Hidden)
	if err != nil {
		a.printer.Notice("warning: %v", err)
		return nil
	}
	entries = a.filterListing(rt, entries)
	if directoriesOnly {
		kept := entries[:0]
		for _, entry := range entries {
			if entry.IsDir {
				kept = append(kept, entry)
			}
		}
		entries = kept
	}
	explorer.Sort(entries, explorer.SortName, false)
	for index, entry := range entries {
		relative, _ := filepath.Rel(rt.Root, entry.Path)
		*out = append(*out, treeEntry{
			Depth:     depth,
			Name:      entry.Name,
			Path:      entry.Path,
			RelPath:   filepath.ToSlash(relative),
			Type:      explorer.TypeLabel(entry),
			Directory: entry.IsDir,
			Symlink:   entry.IsSymlink,
			Broken:    entry.Broken,
			Last:      index == len(entries)-1,
		})
		if entry.IsDir {
			if rt.Filters.Prunes(filters.Target{Path: entry.Path, RelPath: relative, Size: entry.Size, ModTime: entry.ModTime, IsDir: true}) {
				continue
			}
			if err := a.walkTree(ctx, rt, entry.Path, depth+1, directoriesOnly, out); err != nil {
				return err
			}
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// search

type searchMatchData struct {
	Path      string `json:"path"`
	RelPath   string `json:"rel_path,omitempty"`
	Name      string `json:"name"`
	Directory bool   `json:"directory,omitempty"`
	Line      int    `json:"line,omitempty"`
	Text      string `json:"text,omitempty"`
}

type searchData struct {
	Query   string            `json:"query"`
	Mode    string            `json:"mode"`
	Matches []searchMatchData `json:"matches"`
	Total   int               `json:"total"`
}

func (a *App) newSearchCommand() *cobra.Command {
	var (
		content  bool
		limit    int
		maxBytes int64
	)
	command := &cobra.Command{
		Use:   "search QUERY [path]",
		Short: "Search file names or contents below a directory",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			if strings.TrimSpace(query) == "" {
				return usagef("search needs a non-empty query")
			}
			var path string
			switch {
			case len(args) == 2:
				if a.flags.From != "" || a.flags.Null {
					return usagef("search takes a path argument or --from, not both")
				}
				path = args[1]
			case a.flags.From != "" || a.flags.Null:
				resolved, err := a.pathArgument("search", nil)
				if err != nil {
					return err
				}
				path = resolved
			default:
				path = "."
			}
			rt, err := a.ResolveDirectory(cmd, path)
			if err != nil {
				return err
			}
			if limit < 0 {
				return usagef("--limit must be zero or greater")
			}
			if maxBytes < 0 {
				return usagef("--max-bytes must be zero or greater")
			}

			mode := search.ByName
			if content {
				mode = search.ByContent
			}
			options := search.Options{
				Root:         rt.Root,
				Query:        query,
				Mode:         mode,
				MaxResults:   limit,
				MaxFileBytes: maxBytes,
				MaxDepth:     rt.MaxDepth,
				ShowHidden:   rt.Hidden,
				Filters:      rt.Filters,
			}
			matches, err := search.Run(cmd.Context(), options)
			if err != nil {
				return runtimef("%v", err)
			}
			data := searchData{Query: query, Mode: mode.Label(), Matches: make([]searchMatchData, 0, len(matches)), Total: len(matches)}
			for _, match := range matches {
				relative, _ := filepath.Rel(rt.Root, match.Path)
				data.Matches = append(data.Matches, searchMatchData{
					Path:      match.Path,
					RelPath:   filepath.ToSlash(relative),
					Name:      filepath.Base(match.Path),
					Directory: match.IsDir,
					Line:      match.Line,
					Text:      match.Text,
				})
			}
			if !a.flags.JSON {
				if len(data.Matches) == 0 {
					a.printer.Notice("no matches")
				} else {
					rows := make([][]string, 0, len(data.Matches))
					for _, match := range data.Matches {
						kind := "file"
						if match.Directory {
							kind = "dir"
						}
						line := ""
						if match.Line > 0 {
							line = fmt.Sprintf("%d", match.Line)
						}
						rows = append(rows, []string{kind, line, match.RelPath, match.Text})
					}
					_ = a.printer.Table([]string{"Type", "Line", "Path", "Text"}, rows)
					a.printer.Summary("%d matches", len(data.Matches))
				}
			}
			if a.flags.JSON {
				return a.emitJSON("search", rt.Root, data)
			}
			return nil
		},
	}
	command.Flags().BoolVar(&content, "content", false, "also match text inside files")
	command.Flags().IntVar(&limit, "limit", 0, "maximum results; zero uses the default")
	command.Flags().Var(newSizeValue(&maxBytes), "max-bytes", "skip files larger than this size during content search")
	return command
}
