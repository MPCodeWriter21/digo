//go:build windows

package trash

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
)

const filetimeEpoch = 116444736000000000

var procGetLogicalDrives = syscall.NewLazyDLL("kernel32.dll").NewProc("GetLogicalDrives")

func trashEntries() ([]Entry, []error) {
	entries := make([]Entry, 0)
	failures := make([]error, 0)
	for _, root := range logicalDrives() {
		bin := filepath.Join(root, "$Recycle.Bin")
		sidDirs, err := os.ReadDir(bin)
		if err != nil {
			if !os.IsNotExist(err) && !os.IsPermission(err) {
				failures = append(failures, fmt.Errorf("read %s: %w", bin, err))
			}
			continue
		}
		for _, sid := range sidDirs {
			if !sid.IsDir() {
				continue
			}
			directory := filepath.Join(bin, sid.Name())
			items, err := os.ReadDir(directory)
			if err != nil {
				if !os.IsPermission(err) {
					failures = append(failures, fmt.Errorf("read %s: %w", directory, err))
				}
				continue
			}
			for _, item := range items {
				name := item.Name()
				if item.IsDir() || len(name) < 2 || !strings.EqualFold(name[:2], "$I") {
					continue
				}
				infoPath := filepath.Join(directory, name)
				data, err := os.ReadFile(infoPath)
				if err != nil {
					failures = append(failures, fmt.Errorf("read %s: %w", infoPath, err))
					continue
				}
				original, deletedAt, size, err := parseRecycleInfo(data)
				if err != nil {
					failures = append(failures, fmt.Errorf("%s: %w", infoPath, err))
					continue
				}
				trashedPath := filepath.Join(directory, "$R"+name[2:])
				actualSize, directoryItem := statEntry(trashedPath)
				if actualSize > 0 {
					size = actualSize
				}
				entries = append(entries, Entry{
					Name:         name,
					Path:         trashedPath,
					OriginalPath: original,
					DeletedAt:    deletedAt,
					Size:         size,
					Directory:    directoryItem,
					InfoPath:     infoPath,
				})
			}
		}
	}
	return entries, failures
}

func logicalDrives() []string {
	mask, _, _ := procGetLogicalDrives.Call()
	drives := make([]string, 0, 4)
	for index := 0; index < 26; index++ {
		if mask&(1<<uint(index)) == 0 {
			continue
		}
		drives = append(drives, string(rune('A'+index))+`:\`)
	}
	return drives
}

// parseRecycleInfo reads a Windows $I metadata file. Version 1 stores a
// fixed-size UTF-16 path; version 2 stores the path length first.
func parseRecycleInfo(data []byte) (string, time.Time, int64, error) {
	if len(data) < 24 {
		return "", time.Time{}, 0, fmt.Errorf("metadata is too short")
	}
	version := binary.LittleEndian.Uint64(data[0:8])
	size := int64(binary.LittleEndian.Uint64(data[8:16]))
	deletedAt := filetimeTime(binary.LittleEndian.Uint64(data[16:24]))

	var encoded []byte
	switch version {
	case 1:
		encoded = data[24:]
	case 2:
		if len(data) < 28 {
			return "", time.Time{}, 0, fmt.Errorf("metadata is too short")
		}
		length := int(binary.LittleEndian.Uint32(data[24:28]))
		if length < 0 || len(data) < 28+length*2 {
			return "", time.Time{}, 0, fmt.Errorf("metadata path is truncated")
		}
		encoded = data[28 : 28+length*2]
	default:
		return "", time.Time{}, 0, fmt.Errorf("unsupported metadata version %d", version)
	}

	original := decodeUTF16(encoded)
	if original == "" {
		return "", time.Time{}, 0, fmt.Errorf("metadata has no path")
	}
	return original, deletedAt, size, nil
}

func decodeUTF16(data []byte) string {
	units := make([]uint16, 0, len(data)/2)
	for index := 0; index+1 < len(data); index += 2 {
		units = append(units, binary.LittleEndian.Uint16(data[index:index+2]))
	}
	for len(units) > 0 && units[len(units)-1] == 0 {
		units = units[:len(units)-1]
	}
	return string(utf16.Decode(units))
}

func filetimeTime(value uint64) time.Time {
	if value == 0 {
		return time.Time{}
	}
	nanoseconds := (int64(value) - filetimeEpoch) * 100
	return time.Unix(0, nanoseconds).UTC()
}
