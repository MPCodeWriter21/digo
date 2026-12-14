// Command demo builds the deterministic file tree used by the README
// screenshots and the demo video. It is not part of the application.
package main

import (
	"archive/tar"
	"compress/gzip"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const (
	demoTime = "2026-11-30T14:05:00Z"

	// tigoCommit pins the real project copied into the demo tree. Tigo is a
	// public MIT project by the same author, so the captures show real code
	// without exposing private files.
	tigoCommit = "654a9827b28a300c1be7184bf456bf727530dd7d"
	tigoURL    = "https://codeload.github.com/MPCodeWriter21/Tigo/tar.gz/" + tigoCommit
)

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

	if err := d.fetchProject("projects/tigo", tigoURL); err != nil {
		return err
	}

	files := map[string]string{
		"downloads/notes.txt":                  "Downloaded files are kept here until reviewed.\n",
		"logs/build.log":                       "2026-11-30T14:01:02Z build started\n2026-11-30T14:01:07Z tests passed\n",
		"logs/debug.log":                       "2026-11-30T14:03:11Z cache warm\n2026-11-30T14:03:12Z index ready\n",
		"notes.old":                            "Old notes that were replaced.\n",
		"report-final.bak":                     "Backup of the final report.\n",
		"~$budget.xlsx":                        "temporary lock file\n",
		".DS_Store":                            "macOS metadata placeholder\n",
		"Thumbs.db":                            "Windows thumbnail cache placeholder\n",
		"empty/placeholder":                    "",
		"cache/node_modules/left-pad/index.js": "module.exports = function leftPad() {};\n",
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
	for _, pair := range [][2]string{
		{"photos/2025/sunrise.jpg", "photos/archive/sunrise.jpg"},
		{"photos/2025/harbor.jpg", "photos/archive/harbor.jpg"},
		{"projects/tigo/cmd/tigo/main.go", "backups/tigo-main.go"},
		{"photos/2024/winter.jpg", "photos/archive/winter-copy.jpg"},
	} {
		if err := d.copy(pair[0], pair[1]); err != nil {
			return err
		}
	}

	if err := d.writePadded("projects/tigo/bin/tigo.exe", 4_600_000, 0x7f); err != nil {
		return err
	}
	if err := d.writePadded("downloads/tigo-release.zip", 1_200_000, 0x5a); err != nil {
		return err
	}
	if err := d.copy("downloads/tigo-release.zip", "backups/tigo-release.zip"); err != nil {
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

// fetchProject extracts a pinned GitHub tarball into rel and adds minimal git
// metadata so the demo tree shows the repository role. Media generation needs
// network access for this step.
func (d *demo) fetchProject(rel, url string) error {
	client := &http.Client{Timeout: 2 * time.Minute}
	response, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("download %s: %w (media generation needs network access)", url, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", url, response.Status)
	}
	uncompressed, err := gzip.NewReader(response.Body)
	if err != nil {
		return fmt.Errorf("read %s: %w", url, err)
	}
	defer func() { _ = uncompressed.Close() }()

	reader := tar.NewReader(uncompressed)
	root := ""
	var total int64
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read %s: %w", url, err)
		}
		name := path.Clean(strings.TrimPrefix(header.Name, "./"))
		parts := strings.SplitN(name, "/", 2)
		if len(parts) < 2 || parts[0] == "." || parts[1] == "" {
			continue
		}
		if root == "" {
			root = parts[0]
		}
		if parts[0] != root {
			continue
		}
		entry := path.Clean(parts[1])
		if entry == "." || entry == ".." || strings.HasPrefix(entry, "../") {
			continue
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := d.mkdir(path.Join(rel, entry)); err != nil {
				return err
			}
		case tar.TypeReg:
			total += header.Size
			if total > 64<<20 {
				return fmt.Errorf("download %s: archive is too large", url)
			}
			mode := header.FileInfo().Mode().Perm()
			if mode == 0 {
				mode = 0o644
			}
			if err := d.writeStream(path.Join(rel, entry), reader, mode); err != nil {
				return err
			}
		}
	}
	if root == "" {
		return fmt.Errorf("download %s: empty archive", url)
	}

	for name, content := range map[string]string{
		".git/HEAD":   "ref: refs/heads/master\n",
		".git/config": "[core]\n\trepositoryformatversion = 0\n",
	} {
		if err := d.write(path.Join(rel, name), content, 0o644); err != nil {
			return err
		}
	}
	// A placeholder pack keeps the synthetic object directory non-empty, so the
	// temp finder does not flag a demo artifact as an empty directory.
	return d.writePadded(path.Join(rel, ".git/objects/pack/pack-demo.pack"), 1024, 0x33)
}

func (d *demo) writeStream(rel string, reader io.Reader, mode os.FileMode) error {
	target := filepath.Join(d.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, reader)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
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
