//go:build linux

package trash

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func trashEntries() ([]Entry, []error) {
	entries := make([]Entry, 0)
	failures := make([]error, 0)
	seen := make(map[string]struct{})

	for _, base := range linuxTrashBases() {
		filesDir := filepath.Join(base, "files")
		infoDir := filepath.Join(base, "info")

		infos, err := os.ReadDir(infoDir)
		if err != nil && !os.IsNotExist(err) {
			failures = append(failures, fmt.Errorf("read %s: %w", infoDir, err))
		}
		for _, info := range infos {
			if info.IsDir() || !strings.HasSuffix(info.Name(), ".trashinfo") {
				continue
			}
			name := strings.TrimSuffix(info.Name(), ".trashinfo")
			if !checkTrashName(name) {
				continue
			}
			infoPath := filepath.Join(infoDir, info.Name())
			data, err := os.ReadFile(infoPath)
			if err != nil {
				failures = append(failures, fmt.Errorf("read %s: %w", infoPath, err))
				continue
			}
			original, deletedAt, err := parseTrashInfo(data)
			if err != nil {
				failures = append(failures, fmt.Errorf("%s: %w", infoPath, err))
				continue
			}
			trashedPath := filepath.Join(filesDir, name)
			size, directory := statEntry(trashedPath)
			entries = append(entries, Entry{
				Name:         name,
				Path:         trashedPath,
				OriginalPath: original,
				DeletedAt:    deletedAt,
				Size:         size,
				Directory:    directory,
				InfoPath:     infoPath,
			})
			seen[trashedPath] = struct{}{}
		}

		files, err := os.ReadDir(filesDir)
		if err != nil {
			if !os.IsNotExist(err) {
				failures = append(failures, fmt.Errorf("read %s: %w", filesDir, err))
			}
			continue
		}
		for _, file := range files {
			trashedPath := filepath.Join(filesDir, file.Name())
			if _, ok := seen[trashedPath]; ok {
				continue
			}
			size, directory := statEntry(trashedPath)
			entries = append(entries, Entry{
				Name:      file.Name(),
				Path:      trashedPath,
				Size:      size,
				Directory: directory,
			})
		}
	}
	return entries, failures
}

// linuxTrashBases returns the home trash and the trashes visible on mounted
// volumes.
func linuxTrashBases() []string {
	bases := make([]string, 0, 4)
	seen := make(map[string]struct{})
	add := func(base string) {
		base = filepath.Clean(base)
		if _, ok := seen[base]; ok {
			return
		}
		seen[base] = struct{}{}
		bases = append(bases, base)
	}

	add(filepath.Join(xdgDataHome(), "Trash"))

	data, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return bases
	}
	uid := strconv.Itoa(os.Getuid())
	for _, mount := range parseMountPoints(data) {
		shared := filepath.Join(mount, ".Trash", uid)
		if info, err := os.Lstat(shared); err == nil && info.IsDir() {
			add(shared)
		}
		owned := filepath.Join(mount, ".Trash-"+uid)
		if info, err := os.Lstat(owned); err == nil && info.IsDir() {
			add(owned)
		}
	}
	return bases
}

// parseMountPoints extracts mount points from /proc/mounts content and decodes
// the kernel's octal escapes.
func parseMountPoints(data []byte) []string {
	mounts := make([]string, 0)
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		fields := bytes.Fields(line)
		if len(fields) < 2 {
			continue
		}
		mounts = append(mounts, decodeMountField(string(fields[1])))
	}
	return mounts
}

func decodeMountField(value string) string {
	replacer := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	return replacer.Replace(value)
}

// checkTrashName rejects names that could escape the trash directory.
func checkTrashName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`)
}

// parseTrashInfo reads a freedesktop .trashinfo file.
func parseTrashInfo(data []byte) (string, time.Time, error) {
	original := ""
	deletedAt := time.Time{}
	inSection := false
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inSection = strings.EqualFold(line, "[Trash Info]")
			continue
		}
		if !inSection {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "path":
			decoded, err := url.PathUnescape(strings.TrimSpace(value))
			if err != nil {
				return "", time.Time{}, fmt.Errorf("decode trash path: %w", err)
			}
			original = decoded
		case "deletiondate":
			parsed, err := time.ParseInLocation("2006-01-02T15:04:05", strings.TrimSpace(value), time.Local)
			if err == nil {
				deletedAt = parsed
			}
		}
	}
	if original == "" {
		return "", time.Time{}, fmt.Errorf("trash info has no path")
	}
	return original, deletedAt, nil
}
