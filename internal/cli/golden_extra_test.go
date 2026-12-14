package cli

import (
	"testing"

	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
)

func TestGoldenList(t *testing.T) {
	data := listData{Entries: []listEntry{{
		Name: "notes.txt", Path: "/data/notes.txt", RelPath: "notes.txt",
		Type: "text", Kind: "file", Size: 12, Mode: "-rw-r--r--",
		ModifiedAt: "2026-12-13T10:30:00Z", Directory: false,
	}}}
	writeGolden(t, "list.golden.json", fixedEnvelope("ls", data))
}

func TestGoldenTree(t *testing.T) {
	data := treeData{
		Entries: []treeEntry{
			{Depth: 0, Name: "data", Path: "/data", RelPath: ".", Type: "dir", Directory: true},
			{Depth: 1, Name: "notes.txt", Path: "/data/notes.txt", RelPath: "notes.txt", Type: "text", Last: true},
		},
		Total: 2,
	}
	writeGolden(t, "tree.golden.json", fixedEnvelope("tree", data))
}

func TestGoldenSearch(t *testing.T) {
	data := searchData{
		Query: "TODO", Mode: "content",
		Matches: []searchMatchData{{
			Path: "/data/main.go", RelPath: "main.go", Name: "main.go", Line: 3, Text: "// TODO: fix",
		}},
		Total: 1,
	}
	writeGolden(t, "search.golden.json", fixedEnvelope("search", data))
}

func TestGoldenInfo(t *testing.T) {
	data := infoData{Entries: []infoEntryData{{
		Path: "/data/notes.txt", Name: "notes.txt", Extension: "txt", Size: 12,
		Mode: "-rw-r--r--", ModifiedAt: "2026-12-13T10:30:00Z", ReadOnly: false,
		Links: 1,
		Content: infoContentData{
			MIME: "text/plain", Kind: "text",
			Fields: []infoFieldData{{Label: "Lines", Value: "1"}},
		},
		SHA256: "abc123",
	}}}
	envelope := fixedEnvelope("info", data)
	envelope.Root = ""
	writeGolden(t, "info.golden.json", envelope)
}

func TestGoldenThemes(t *testing.T) {
	data := themesData{
		Themes: []themeEntryData{
			{Name: "digo-dark", Description: "Default dark palette", Source: "builtin"},
			{Name: "custom", Source: "custom"},
		},
		Total: 2,
	}
	envelope := fixedEnvelope("themes list", data)
	envelope.Root = ""
	writeGolden(t, "themes.golden.json", envelope)
}

func TestGoldenThemeShow(t *testing.T) {
	data := themeShowData{
		Name: "digo-dark", Description: "Default dark palette", Source: "builtin",
		Colors: themeColorsData{
			Background: "#000000", Foreground: "#ffffff", Accent: "#00ffff",
			Muted: "#888888", Border: "#444444", Selection: "#333333",
			Selected: "#222222", Error: "#ff0000", Success: "#00ff00", Warning: "#ffff00",
		},
	}
	envelope := fixedEnvelope("themes show", data)
	envelope.Root = ""
	writeGolden(t, "theme-show.golden.json", envelope)
}

func TestGoldenMutation(t *testing.T) {
	data := mutationData{
		DryRun: true,
		Operations: []mutationOperation{
			{Action: "copy", Source: "/data/a.txt", Destination: "/data/b.txt", Mode: "copy", Status: "planned"},
			{Action: "copy", Source: "/data/gone.txt", Status: "failed", Error: "source does not exist"},
		},
		Succeeded: 0,
		Failed:    1,
	}
	envelope := fixedEnvelope("copy", data)
	envelope.Root = ""
	writeGolden(t, "mutation.golden.json", envelope)
}

func TestGoldenBatchPlan(t *testing.T) {
	data := batchPlanData{
		Command: "batch rename", Root: "/data", Policy: "abort", DryRun: true,
		Changes: []batchChangeData{
			{Old: "/data/a.txt", New: "/data/pre-a.txt", Status: "ok"},
			{Old: "/data/b.txt", New: "/data/pre-b.txt", Status: "conflict", Reason: "target already exists"},
			{Old: "/data/c.txt", New: "/data/c.txt", Status: "unchanged"},
		},
		OK: 1, Conflict: 1, Unchanged: 1,
	}
	writeGolden(t, "batch-plan.golden.json", fixedEnvelope("batch rename", data))
}

func TestGoldenBatchList(t *testing.T) {
	data := batchListData{
		Journals: []batchJournalData{{
			ID: "20261213-123456-abcd1234", Command: "batch rename",
			CreatedAt: "2026-12-13T12:34:56Z", Root: "/data", Entries: 2,
		}},
		Total: 1,
	}
	envelope := fixedEnvelope("batch list", data)
	envelope.Root = ""
	writeGolden(t, "batch-list.golden.json", envelope)
}

func TestGoldenBatchUndo(t *testing.T) {
	data := batchUndoData{
		ID: "20261213-123456-abcd1234", Command: "batch rename", Undone: 2,
		Errors: []string{},
	}
	envelope := fixedEnvelope("batch undo", data)
	envelope.Root = ""
	writeGolden(t, "batch-undo.golden.json", envelope)
}

func TestGoldenBatchRedo(t *testing.T) {
	data := batchRedoData{
		ID: "20261213-123456-abcd1234", Command: "batch rename", Redone: 2,
		Errors: []string{},
	}
	envelope := fixedEnvelope("batch redo", data)
	envelope.Root = ""
	writeGolden(t, "batch-redo.golden.json", envelope)
}

func TestGoldenConfigPayloads(t *testing.T) {
	path := configPathData{
		ReadPath:  "/home/user/.config/digo/config.toml",
		WritePath: "/home/user/.config/digo/config.toml",
		Exists:    true,
	}
	writeGolden(t, "config-path.golden.json", fixedEnvelope("config path", path))

	show := configShowData{
		Path: "/home/user/.config/digo/config.toml", Exists: true,
		TOML: "theme = \"digo-dark\"\n",
	}
	writeGolden(t, "config-show.golden.json", fixedEnvelope("config show", show))

	value := configValueData{Key: "analysis.workers", Value: 4}
	writeGolden(t, "config-value.golden.json", fixedEnvelope("config get", value))
}

func TestGoldenTrashPayloads(t *testing.T) {
	list := trashListData{
		Entries: []trashEntryData{{
			Name: "notes.txt", Path: "/home/user/.local/share/Trash/files/notes.txt",
			OriginalPath: "/home/user/notes.txt", DeletedAt: "2026-12-13T10:30:00Z",
			Size: 12, Directory: false,
		}},
		Total: 1,
	}
	writeGolden(t, "trash-list.golden.json", fixedEnvelope("trash list", list))

	restore := trashRestoreData{
		Restored: []trashRestoredData{{Name: "notes.txt", Target: "/home/user/notes.txt"}},
		Failed:   []string{},
	}
	writeGolden(t, "trash-restore.golden.json", fixedEnvelope("trash restore", restore))
}

func TestGoldenSystem(t *testing.T) {
	data := systemData{
		Sections: []string{"host", "cpu", "memory"},
		Host: &hostData{
			Hostname: "workstation", OS: "linux", Kernel: "6.8", Arch: "amd64",
			Uptime: "2h", UptimeKnown: true,
		},
		CPU: &cpuData{
			Model: "Example CPU", Sockets: 1, PhysicalCores: 8, LogicalCores: 16,
			FrequencyMHz: 3600,
		},
		Memory: &memoryData{Total: 34359738368, Used: 17179869184, Available: 17179869184},
		GPUs:   []gpuData{{Name: "Example GPU", Vendor: "Example", Memory: 8589934592, Driver: "1.0"}},
		Disks: []diskData{{
			Mount: "/", Device: "/dev/sda1", Filesystem: "ext4",
			Total: 512000000000, Free: 256000000000,
		}},
		Networks: []networkData{{
			Name: "eth0", MAC: "00:11:22:33:44:55",
			Addresses: []string{"192.0.2.10/24"}, Up: true, MTU: 1500, Hardware: true,
		}},
		Health: &healthData{
			Temperatures: []temperatureData{{Source: "cpu", Celsius: 42.5}},
			SMART:        []smartData{{Device: "/dev/sda", Health: "passed"}},
		},
	}
	envelope := fixedEnvelope("system", data)
	envelope.Root = ""
	writeGolden(t, "system.golden.json", envelope)
}

func TestGoldenVersion(t *testing.T) {
	data := schema.VersionData{Version: "v1.2.3", Commit: "abc123", Date: "2026-12-13"}
	envelope := fixedEnvelope("version", data)
	envelope.Root = ""
	writeGolden(t, "version.golden.json", envelope)
}

func TestGoldenSpecial(t *testing.T) {
	data := specialData{
		Total: 1, Bytes: 4096,
		Directories: []specialEntry{{
			Path: "/data/.git", RelPath: ".git", Kind: "git", Label: "Git repository", Bytes: 4096,
		}},
	}
	writeGolden(t, "special.golden.json", fixedEnvelope("special", data))
}

func TestGoldenSize(t *testing.T) {
	data := sizeData{
		Total: 2, Bytes: 4096,
		Directories: []sizeEntry{
			{Path: "/data/src", RelPath: "src", Bytes: 4096, Files: 2},
		},
	}
	writeGolden(t, "size.golden.json", fixedEnvelope("size", data))
}
