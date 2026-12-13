package cli

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/MPCodeWriter21/digo-tui/internal/analyzer"
)

// KeepPolicy selects which copy of each duplicate group to keep.
type KeepPolicy string

// Supported keep policies.
const (
	KeepNewest       KeepPolicy = "newest"
	KeepOldest       KeepPolicy = "oldest"
	KeepFirst        KeepPolicy = "first"
	KeepLast         KeepPolicy = "last"
	KeepShortest     KeepPolicy = "shortest"
	KeepLongest      KeepPolicy = "longest"
	KeepShortestName KeepPolicy = "shortest-name"
	KeepLongestName  KeepPolicy = "longest-name"
)

// ParseKeepPolicy validates a --keep value.
func ParseKeepPolicy(value string) (KeepPolicy, error) {
	policy := KeepPolicy(strings.ToLower(strings.TrimSpace(value)))
	switch policy {
	case KeepNewest, KeepOldest, KeepFirst, KeepLast, KeepShortest, KeepLongest,
		KeepShortestName, KeepLongestName:
		return policy, nil
	default:
		return "", fmt.Errorf("unknown keep policy %q; use newest, oldest, first, last, shortest, longest, shortest-name, or longest-name", value)
	}
}

// SelectedItem is one copy the keep policy would remove.
type SelectedItem struct {
	Path       string `json:"path"`
	RelPath    string `json:"rel_path,omitempty"`
	Name       string `json:"name,omitempty"`
	Size       int64  `json:"size"`
	ModifiedAt string `json:"modified_at,omitempty"`
	Kind       string `json:"kind"`
	Group      int    `json:"group"`
}

type keepCandidate struct {
	path    string
	relPath string
	name    string
	size    int64
	modTime time.Time
	kind    string
	group   int
}

func (c keepCandidate) selected() SelectedItem {
	item := SelectedItem{
		Path:    c.path,
		RelPath: c.relPath,
		Name:    c.name,
		Size:    c.size,
		Kind:    c.kind,
		Group:   c.group,
	}
	if !c.modTime.IsZero() {
		item.ModifiedAt = c.modTime.UTC().Format(time.RFC3339)
	}
	return item
}

// selectRemovals applies policy to every group and returns the copies to
// remove. The keeper of each group is excluded. Ties fall back to the relative
// path so the result is deterministic.
func selectRemovals(result analyzer.DuplicateResult, policy KeepPolicy) []SelectedItem {
	selected := make([]SelectedItem, 0)
	groupIndex := 0
	apply := func(candidates []keepCandidate) {
		if len(candidates) < 2 {
			return
		}
		sort.SliceStable(candidates, func(i, j int) bool {
			return keepFirst(candidates[i], candidates[j], policy)
		})
		for _, candidate := range candidates[1:] {
			selected = append(selected, candidate.selected())
		}
	}

	for _, group := range result.Groups {
		apply(fileCandidates(group, groupIndex))
		groupIndex++
	}
	for _, group := range result.FuzzyGroups {
		apply(fileCandidates(group, groupIndex))
		groupIndex++
	}
	for _, group := range result.DirectoryGroups {
		candidates := make([]keepCandidate, 0, len(group.Copies))
		for _, copy := range group.Copies {
			candidates = append(candidates, keepCandidate{
				path:    copy.Path,
				relPath: copy.RelPath,
				name:    filepath.Base(copy.Path),
				size:    copy.Size,
				modTime: copy.ModTime,
				kind:    "directory",
				group:   groupIndex,
			})
		}
		apply(candidates)
		groupIndex++
	}

	sort.Slice(selected, func(i, j int) bool {
		if selected[i].Group != selected[j].Group {
			return selected[i].Group < selected[j].Group
		}
		return selected[i].Path < selected[j].Path
	})
	return selected
}

func fileCandidates(group analyzer.DuplicateGroup, index int) []keepCandidate {
	candidates := make([]keepCandidate, 0, len(group.Files))
	for _, file := range group.Files {
		candidates = append(candidates, keepCandidate{
			path:    file.Path,
			relPath: file.RelPath,
			name:    file.Name,
			size:    file.Size,
			modTime: file.ModTime,
			kind:    "file",
			group:   index,
		})
	}
	return candidates
}

// keepFirst reports whether a ranks before b, meaning a is the copy to keep.
func keepFirst(a, b keepCandidate, policy KeepPolicy) bool {
	switch policy {
	case KeepNewest:
		if !a.modTime.Equal(b.modTime) {
			return a.modTime.After(b.modTime)
		}
	case KeepOldest:
		if !a.modTime.Equal(b.modTime) {
			return a.modTime.Before(b.modTime)
		}
	case KeepFirst:
		if a.relPath != b.relPath {
			return a.relPath < b.relPath
		}
	case KeepLast:
		if a.relPath != b.relPath {
			return a.relPath > b.relPath
		}
	case KeepShortest:
		if len(a.relPath) != len(b.relPath) {
			return len(a.relPath) < len(b.relPath)
		}
	case KeepLongest:
		if len(a.relPath) != len(b.relPath) {
			return len(a.relPath) > len(b.relPath)
		}
	case KeepShortestName:
		if len(a.name) != len(b.name) {
			return len(a.name) < len(b.name)
		}
	case KeepLongestName:
		if len(a.name) != len(b.name) {
			return len(a.name) > len(b.name)
		}
	}
	return a.relPath < b.relPath
}
