//go:build windows

package trash

import (
	"encoding/binary"
	"testing"
	"time"
	"unicode/utf16"
)

func encodeRecycleInfo(version uint64, size int64, deletedAt time.Time, path string, withLength bool) []byte {
	data := make([]byte, 0, 64)
	appendUint64 := func(value uint64) {
		buffer := make([]byte, 8)
		binary.LittleEndian.PutUint64(buffer, value)
		data = append(data, buffer...)
	}
	appendUint64(version)
	appendUint64(uint64(size))
	appendUint64(uint64(deletedAt.UnixNano()/100 + filetimeEpoch))

	units := utf16.Encode([]rune(path))
	encoded := make([]byte, 0, len(units)*2+2)
	for _, unit := range units {
		buffer := make([]byte, 2)
		binary.LittleEndian.PutUint16(buffer, unit)
		encoded = append(encoded, buffer...)
	}
	if withLength {
		length := make([]byte, 4)
		binary.LittleEndian.PutUint32(length, uint32(len(units)))
		data = append(data, length...)
	}
	data = append(data, encoded...)
	if !withLength {
		data = append(data, 0x00, 0x00)
	}
	return data
}

func TestParseRecycleInfoVersions(t *testing.T) {
	deletedAt := time.Date(2026, 12, 13, 10, 30, 0, 0, time.UTC)
	original := `C:\Users\example\notes.txt`

	version2 := encodeRecycleInfo(2, 42, deletedAt, original, true)
	path, when, size, err := parseRecycleInfo(version2)
	if err != nil {
		t.Fatalf("version 2: %v", err)
	}
	if path != original || size != 42 {
		t.Fatalf("version 2 = %q %d", path, size)
	}
	if !when.Equal(deletedAt) {
		t.Fatalf("version 2 time = %s, want %s", when, deletedAt)
	}

	version1 := encodeRecycleInfo(1, 7, deletedAt, original, false)
	path, _, size, err = parseRecycleInfo(version1)
	if err != nil {
		t.Fatalf("version 1: %v", err)
	}
	if path != original || size != 7 {
		t.Fatalf("version 1 = %q %d", path, size)
	}

	if _, _, _, err := parseRecycleInfo([]byte("short")); err == nil {
		t.Fatal("short metadata accepted")
	}
	if _, _, _, err := parseRecycleInfo(encodeRecycleInfo(9, 1, deletedAt, original, true)); err == nil {
		t.Fatal("unknown version accepted")
	}
}

func TestFiletimeTimeZero(t *testing.T) {
	if !filetimeTime(0).IsZero() {
		t.Fatal("zero filetime is not the zero time")
	}
}
