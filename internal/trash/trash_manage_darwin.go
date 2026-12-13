//go:build darwin

package trash

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// darwinSidecar records the original path next to an item Digo trashed, because
// Finder keeps no per-item metadata Digo can read back.
type darwinSidecar struct {
	Path      string `json:"path"`
	DeletedAt string `json:"deleted_at"`
}

func darwinSidecarPath(trashed string) string {
	return filepath.Join(filepath.Dir(trashed), ".digo-"+filepath.Base(trashed)+".json")
}

func writeDarwinSidecar(trashed, original string, deletedAt string) error {
	path := darwinSidecarPath(trashed)
	data, err := json.MarshalIndent(darwinSidecar{Path: original, DeletedAt: deletedAt}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func readDarwinSidecar(trashed string) (string, string) {
	data, err := os.ReadFile(darwinSidecarPath(trashed))
	if err != nil {
		return "", ""
	}
	var sidecar darwinSidecar
	if err := json.Unmarshal(data, &sidecar); err != nil {
		return "", ""
	}
	return sidecar.Path, sidecar.DeletedAt
}

func parseDarwinTime(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, err
	}
	return parsed, nil
}

func trashEntries() ([]Entry, []error) {
	entries := make([]Entry, 0)
	failures := make([]error, 0)
	for _, directory := range darwinTrashDirectories() {
		items, err := os.ReadDir(directory)
		if err != nil {
			if !os.IsNotExist(err) {
				failures = append(failures, fmt.Errorf("read %s: %w", directory, err))
			}
			continue
		}
		for _, item := range items {
			name := item.Name()
			if strings.HasPrefix(name, ".digo-") || name == ".DS_Store" {
				continue
			}
			trashedPath := filepath.Join(directory, name)
			size, isDir := statEntry(trashedPath)
			original, deletedAt := readDarwinSidecar(trashedPath)
			entry := Entry{
				Name:         name,
				Path:         trashedPath,
				OriginalPath: original,
				Size:         size,
				Directory:    isDir,
			}
			if deletedAt != "" {
				entry.DeletedAt, _ = parseDarwinTime(deletedAt)
			}
			if entry.DeletedAt.IsZero() {
				if info, err := item.Info(); err == nil {
					entry.DeletedAt = info.ModTime()
				}
			}
			if original != "" {
				entry.InfoPath = darwinSidecarPath(trashedPath)
			}
			entries = append(entries, entry)
		}
	}
	return entries, failures
}

func darwinTrashDirectories() []string {
	directories := make([]string, 0, 3)
	seen := make(map[string]struct{})
	add := func(directory string) {
		directory = filepath.Clean(directory)
		if _, ok := seen[directory]; ok {
			return
		}
		seen[directory] = struct{}{}
		directories = append(directories, directory)
	}

	home, err := os.UserHomeDir()
	if err == nil {
		add(filepath.Join(home, ".Trash"))
	}
	volumes, err := os.ReadDir("/Volumes")
	if err != nil {
		return directories
	}
	uid := strconv.Itoa(os.Getuid())
	for _, volume := range volumes {
		if !volume.IsDir() {
			continue
		}
		directory := filepath.Join("/Volumes", volume.Name(), ".Trashes", uid)
		if info, err := os.Lstat(directory); err == nil && info.IsDir() {
			add(directory)
		}
	}
	return directories
}
