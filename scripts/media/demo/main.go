// Command demo builds the deterministic file tree used by the README
// screenshots and the demo video. It is not part of the application.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const demoTime = "2026-11-30T14:05:00Z"

func main() {
	root := flag.String("root", "tmp/media/_demo", "directory to create")
	flag.Parse()
	if err := run(*root); err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		os.Exit(1)
	}
}

type demo struct {
	root  string
	stamp time.Time
	dirs  []string
}

func run(root string) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	prefix := strings.ToLower(cwd + string(filepath.Separator))
	if !strings.HasPrefix(strings.ToLower(abs), prefix) {
		return fmt.Errorf("root %s is outside the working directory %s", abs, cwd)
	}
	if filepath.Dir(abs) == abs {
		return fmt.Errorf("refusing to replace the filesystem root")
	}
	stamp, err := time.Parse(time.RFC3339, demoTime)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(abs); err != nil {
		return err
	}
	d := &demo{root: abs, stamp: stamp}
	if err := d.build(); err != nil {
		return err
	}
	return d.finish()
}

func (d *demo) build() error {
	for _, dir := range []string{
		"projects/aurora/cmd/aurora",
		"projects/aurora/internal/scan",
		"projects/aurora/internal/report",
		"projects/aurora/internal/app",
		"projects/aurora/docs",
		"projects/aurora/scripts",
		"projects/aurora/assets",
		"projects/aurora/bin",
		"projects/aurora/.git",
		"projects/aurora/.github/workflows",
		"projects/atlas",
		"photos/2025",
		"photos/2024",
		"photos/archive",
		"downloads",
		"cache/node_modules/left-pad",
		"cache/node_modules/picocolors",
		"cache/__pycache__",
		"cache/.cache/pip",
		"logs",
		"backups",
		"venv/bin",
		"empty/no-content",
	} {
		if err := d.mkdir(dir); err != nil {
			return err
		}
	}

	files := map[string]string{
		"projects/aurora/README.md": `# Aurora

A small file inventory service used by the demo workspace.

Aurora walks a directory tree, records every regular file with its size,
and writes the inventory as JSON. It is intentionally small: one scanner,
one reporter, and a command that wires them together.

## Layout

- ` + "`cmd/aurora`" + ` starts the HTTP server.
- ` + "`internal/scan`" + ` walks a directory tree.
- ` + "`internal/report`" + ` renders the results as JSON.
- ` + "`internal/app`" + ` holds the request handlers.
- ` + "`scripts/dev.sh`" + ` runs the tests and the server together.
- ` + "`docs/guide.md`" + ` explains the configuration keys.

## Development

` + "```bash" + `
go test ./...
go run ./cmd/aurora --root .
` + "```" + `

The walker skips symbolic links and reports unreadable entries instead of
failing the whole scan. Sizes are reported in bytes; the reporter leaves
formatting to the client.

## Output

` + "```json" + `
{
  "root": ".",
  "files": [
    {"path": "README.md", "size": 357},
    {"path": "go.mod", "size": 35}
  ]
}
` + "```" + `

## Notes

The example data is synthetic. Nothing in this tree is a real user file.
`,
		"projects/aurora/LICENSE": `MIT License

Copyright (c) 2026 Aurora contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction.
`,
		"projects/aurora/Makefile": `.PHONY: build test

build:
	go build -o bin/aurora ./cmd/aurora

test:
	go test ./...
`,
		"projects/aurora/docs/guide.md": "# Guide\n\nAurora reads one flag: `--root`. The default is the current directory.\n\nRun `go test ./...` before a change and keep the JSON shape stable.\n",
		"projects/aurora/internal/app/server.go": `package app

import (
	"net/http"

	"example.com/aurora/internal/scan"
)

// New returns the HTTP handler used by the demo server.
func New(root string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/inventory", func(w http.ResponseWriter, r *http.Request) {
		result, err := scan.Walk(root)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, result)
	})
	return mux
}
`,
		"projects/aurora/internal/app/respond.go": `package app

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
`,
		"projects/aurora/scripts/dev.sh": "#!/usr/bin/env sh\nset -eu\ngo test ./...\ngo run ./cmd/aurora --root .\n",
		"projects/aurora/Dockerfile": `FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN go build -o /bin/aurora ./cmd/aurora

FROM scratch
COPY --from=build /bin/aurora /aurora
ENTRYPOINT ["/aurora"]
`,
		"projects/aurora/go.sum": "",
		"projects/aurora/CHANGELOG.md": `# Changelog

## [Unreleased]

### Added

- JSON inventory output.
- Unreadable entries are reported, not fatal.
`,
		"projects/aurora/coverage.out": "mode: set\nexample.com/aurora/internal/scan/scan.go:21.1,40.2 6 1\n",
		"projects/aurora/go.mod": `module example.com/aurora

go 1.27
`,
		"projects/aurora/main.go": `package main

import (
	"log"
	"os"

	"example.com/aurora/internal/report"
	"example.com/aurora/internal/scan"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	result, err := scan.Walk(root)
	if err != nil {
		log.Fatal(err)
	}
	if err := report.JSON(os.Stdout, result); err != nil {
		log.Fatal(err)
	}
}
`,
		"projects/aurora/cmd/aurora/main.go": `package main

import "fmt"

func main() {
	fmt.Println("aurora: demo command")
}
`,
		"projects/aurora/internal/scan/scan.go": `package scan

import (
	"io/fs"
	"path/filepath"
)

// Result is the inventory produced by Walk.
type Result struct {
	Root  string
	Files []Entry
}

// Entry describes one regular file.
type Entry struct {
	Path string
	Size int64
}

// Walk collects every regular file below root.
func Walk(root string) (Result, error) {
	result := Result{Root: root}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		result.Files = append(result.Files, Entry{Path: path, Size: info.Size()})
		return nil
	})
	return result, err
}
`,
		"projects/aurora/internal/report/report.go": `package report

import (
	"encoding/json"
	"io"

	"example.com/aurora/internal/scan"
)

// JSON writes result as indented JSON.
func JSON(w io.Writer, result scan.Result) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}
`,
		"projects/aurora/.git/HEAD":                "ref: refs/heads/main\n",
		"projects/aurora/.git/config":              "[core]\n\trepositoryformatversion = 0\n",
		"projects/aurora/.github/workflows/ci.yml": "name: CI\non: [push]\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@v4\n      - run: go test ./...\n",
		"projects/atlas/README.md":                 "Atlas is an archived prototype.\n\nSee ../aurora for the active project.\n",
		"projects/atlas/notes.md":                  "Ideas:\n\n- index files by content\n- compare directory trees\n- export a compact report\n",
		"downloads/notes.txt":                      "Downloaded files are kept here until reviewed.\n",
		"logs/build.log":                           "2026-11-30T14:01:02Z build started\n2026-11-30T14:01:07Z tests passed\n",
		"logs/debug.log":                           "2026-11-30T14:03:11Z cache warm\n2026-11-30T14:03:12Z index ready\n",
		"notes.old":                                "Old notes that were replaced.\n",
		"report-final.bak":                         "Backup of the final report.\n",
		"~$budget.xlsx":                            "temporary lock file\n",
		".DS_Store":                                "macOS metadata placeholder\n",
		"Thumbs.db":                                "Windows thumbnail cache placeholder\n",
		"empty/placeholder":                        "",
		"cache/node_modules/left-pad/index.js":     "module.exports = function leftPad() {};\n",
		"cache/node_modules/left-pad/package.json": "{\"name\":\"left-pad\",\"version\":\"1.3.0\"}\n",
		"cache/node_modules/picocolors/index.js":   "module.exports = { bold: String, dim: String };\n",
		"cache/__pycache__/scan.cpython-311.pyc":   "synthetic bytecode placeholder\n",
		"cache/.cache/pip/selfcheck.json":          "{\"version\":\"24.0\"}\n",
		"venv/pyvenv.cfg":                          "home = /usr/bin\ninclude-system-site-packages = false\nversion = 3.11.9\n",
		"venv/bin/activate":                        "# synthetic virtualenv activation script\n",
		"photos/2025/README.txt":                   "Synthetic photos for the demo. No real images.\n",
	}
	for name, content := range files {
		if err := d.write(name, content, 0o644); err != nil {
			return err
		}
	}

	if err := d.image("photos/2025/sunrise.jpg", 1920, 1080, 0); err != nil {
		return err
	}
	if err := d.image("photos/2025/harbor.jpg", 1280, 720, 1); err != nil {
		return err
	}
	if err := d.image("photos/2024/winter.jpg", 1024, 768, 2); err != nil {
		return err
	}
	if err := d.image("projects/aurora/assets/banner.png", 1200, 420, 3); err != nil {
		return err
	}

	for _, pair := range [][2]string{
		{"photos/2025/sunrise.jpg", "photos/archive/sunrise.jpg"},
		{"photos/2025/harbor.jpg", "photos/archive/harbor.jpg"},
		{"projects/aurora/main.go", "backups/aurora-main.go"},
		{"photos/2024/winter.jpg", "photos/archive/winter-copy.jpg"},
	} {
		if err := d.copy(pair[0], pair[1]); err != nil {
			return err
		}
	}

	if err := d.writePadded("projects/aurora/bin/aurora.exe", 4_600_000, 0x7f); err != nil {
		return err
	}
	if err := d.writePadded("downloads/atlas.zip", 1_200_000, 0x5a); err != nil {
		return err
	}
	if err := d.copy("downloads/atlas.zip", "backups/atlas.zip"); err != nil {
		return err
	}
	if err := d.writePadded("downloads/installer.tmp", 180_000, 0x31); err != nil {
		return err
	}

	// A broken symlink is a best-effort detail: Windows may refuse symlinks
	// without developer mode. The rest of the tree remains valid.
	link := filepath.Join(d.root, "broken-link")
	if err := os.Symlink("missing-target", link); err != nil {
		fmt.Fprintf(os.Stderr, "demo: skipping broken symlink: %v\n", err)
	}
	return nil
}

func (d *demo) mkdir(rel string) error {
	path := filepath.Join(d.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}
	d.dirs = append(d.dirs, path)
	return nil
}

func (d *demo) write(rel, content string, mode os.FileMode) error {
	path := filepath.Join(d.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), mode)
}

func (d *demo) writePadded(rel string, size int, fill byte) error {
	path := filepath.Join(d.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data := make([]byte, size)
	for index := range data {
		data[index] = fill
	}
	return os.WriteFile(path, data, 0o644)
}

func (d *demo) copy(from, to string) error {
	source := filepath.Join(d.root, filepath.FromSlash(from))
	target := filepath.Join(d.root, filepath.FromSlash(to))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}

func (d *demo) image(rel string, width, height int, variant int) error {
	path := filepath.Join(d.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{sky(variant)}, image.Point{}, draw.Src)
	for y := height / 2; y < height; y++ {
		shade := uint8(30 + 30*variant)
		draw.Draw(img, image.Rect(0, y, width, y+1), &image.Uniform{color.RGBA{shade, shade + 10, shade + 30, 255}}, image.Point{}, draw.Src)
	}
	cx, cy, radius := width/2, height/3, min(width, height)/7
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= radius*radius {
				img.Set(x, y, color.RGBA{255, 205 + uint8(variant*5), 120, 255})
			}
		}
	}
	for band := 0; band < 4; band++ {
		y := height/2 + band*height/18
		draw.Draw(img, image.Rect(0, y, width, y+height/40), &image.Uniform{color.RGBA{20, 40 + uint8(band*8), 70, 255}}, image.Point{}, draw.Src)
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if strings.EqualFold(filepath.Ext(rel), ".png") {
		err = png.Encode(file, img)
	} else {
		err = jpeg.Encode(file, img, &jpeg.Options{Quality: 88})
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	return err
}

func sky(variant int) color.RGBA {
	base := []color.RGBA{
		{90, 160, 220, 255},
		{240, 160, 100, 255},
		{150, 170, 210, 255},
		{100, 120, 190, 255},
	}
	return base[variant%len(base)]
}

func (d *demo) finish() error {
	return filepath.WalkDir(d.root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		return os.Chtimes(path, d.stamp, d.stamp)
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
