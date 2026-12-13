//go:build linux

package trash

import (
	"testing"
	"time"
)

func TestParseTrashInfo(t *testing.T) {
	data := []byte("[Trash Info]\nPath=%2Fhome%2Fuser%2Fmy%20file.txt\nDeletionDate=2026-12-13T10:30:00\n")
	original, deletedAt, err := parseTrashInfo(data)
	if err != nil {
		t.Fatalf("parseTrashInfo: %v", err)
	}
	if original != "/home/user/my file.txt" {
		t.Fatalf("path = %q", original)
	}
	want := time.Date(2026, 12, 13, 10, 30, 0, 0, time.Local)
	if !deletedAt.Equal(want) {
		t.Fatalf("time = %s, want %s", deletedAt, want)
	}

	if _, _, err := parseTrashInfo([]byte("[Trash Info]\nDeletionDate=2026-12-13T10:30:00\n")); err == nil {
		t.Fatal("metadata without a path accepted")
	}
}

func TestParseMountPoints(t *testing.T) {
	data := []byte("/dev/sda1 / ext4 rw 0 0\n/dev/sdb1 /media/user/My\\040Disk vfat rw 0 0\n")
	mounts := parseMountPoints(data)
	if len(mounts) != 2 {
		t.Fatalf("mounts = %v", mounts)
	}
	if mounts[0] != "/" || mounts[1] != "/media/user/My Disk" {
		t.Fatalf("mounts = %v", mounts)
	}
}
