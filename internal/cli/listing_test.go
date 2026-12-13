package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func decodeData[T any](t *testing.T, stdout string) T {
	t.Helper()
	var envelope struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("decode: %v\n%s", err, stdout)
	}
	return envelope.Data
}

func mustWrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestListHidesHiddenSortsByType(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "b.txt"), []byte("x"))
	mustWrite(t, filepath.Join(dir, "a.log"), []byte("x"))
	mustWrite(t, filepath.Join(dir, "c.txt"), []byte("x"))
	mustWrite(t, filepath.Join(dir, ".secret"), []byte("x"))
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runCLI(t, "-c", "ls", dir, "--json")
	if code != ExitOK {
		t.Fatalf("exit = %d (stderr %q)", code, stderr)
	}
	data := decodeData[listData](t, stdout)
	if len(data.Entries) != 4 {
		t.Fatalf("entries = %v", data.Entries)
	}
	if data.Entries[0].Name != "nested" || !data.Entries[0].Directory {
		t.Fatalf("directory not first: %v", data.Entries[0])
	}

	code, stdout, stderr = runCLI(t, "-c", "ls", dir, "--json", "--hidden")
	if code != ExitOK {
		t.Fatalf("hidden exit = %d (stderr %q)", code, stderr)
	}
	if data := decodeData[listData](t, stdout); len(data.Entries) != 5 {
		t.Fatalf("hidden entries = %v", data.Entries)
	}

	code, stdout, stderr = runCLI(t, "-c", "ls", dir, "--json", "--sort", "type")
	if code != ExitOK {
		t.Fatalf("type exit = %d (stderr %q)", code, stderr)
	}
	data = decodeData[listData](t, stdout)
	types := make([]string, 0, len(data.Entries))
	for _, entry := range data.Entries {
		types = append(types, entry.Type)
	}
	for index := 1; index < len(types); index++ {
		if strings.ToLower(types[index-1]) > strings.ToLower(types[index]) {
			t.Fatalf("types not sorted: %v", types)
		}
	}

	code, _, stderr = runCLI(t, "-c", "ls", dir, "--sort", "nope")
	if code != ExitUsage || !strings.Contains(stderr, "--sort") {
		t.Fatalf("bad sort exit = %d (stderr %q)", code, stderr)
	}
}

func TestTreeDirectoriesOnlyAndDepth(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "top.txt"), []byte("x"))
	mustWrite(t, filepath.Join(dir, "first", "second", "deep.txt"), []byte("x"))

	code, stdout, stderr := runCLI(t, "-c", "tree", dir, "--json")
	if code != ExitOK {
		t.Fatalf("exit = %d (stderr %q)", code, stderr)
	}
	if data := decodeData[treeData](t, stdout); data.Total != 4 {
		t.Fatalf("total = %d, want 4", data.Total)
	}

	code, stdout, stderr = runCLI(t, "-c", "tree", dir, "--json", "--directories")
	if code != ExitOK {
		t.Fatalf("directories exit = %d (stderr %q)", code, stderr)
	}
	data := decodeData[treeData](t, stdout)
	for _, entry := range data.Entries {
		if !entry.Directory {
			t.Fatalf("file in directories-only tree: %v", entry)
		}
	}

	code, stdout, stderr = runCLI(t, "-c", "tree", dir, "--json", "--depth", "1")
	if code != ExitOK {
		t.Fatalf("depth exit = %d (stderr %q)", code, stderr)
	}
	if data := decodeData[treeData](t, stdout); data.Total != 2 {
		t.Fatalf("depth total = %d, want 2", data.Total)
	}
}

func TestSearchContentFiltersBinaryAndLimits(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "notes.txt"), []byte("first line\nthe secret token\nlast line\n"))
	mustWrite(t, filepath.Join(dir, "binary.bin"), append([]byte{0x00, 0x01}, []byte("the secret token")...))
	mustWrite(t, filepath.Join(dir, ".hidden.txt"), []byte("the secret token"))
	mustWrite(t, filepath.Join(dir, "sub", "deep.txt"), []byte("the secret token"))

	code, stdout, stderr := runCLI(t, "-c", "search", "secret", dir, "--content", "--json")
	if code != ExitOK {
		t.Fatalf("exit = %d (stderr %q)", code, stderr)
	}
	data := decodeData[searchData](t, stdout)
	seen := map[string]bool{}
	for _, match := range data.Matches {
		seen[match.Name] = true
	}
	if !seen["notes.txt"] || !seen["deep.txt"] {
		t.Fatalf("missing text matches: %v", data.Matches)
	}
	if seen["binary.bin"] || seen[".hidden.txt"] {
		t.Fatalf("binary or hidden file matched: %v", data.Matches)
	}
	if data.Mode != "names and contents" {
		t.Fatalf("mode = %q", data.Mode)
	}

	code, stdout, stderr = runCLI(t, "-c", "search", "secret", dir, "--content", "--max-bytes", "4", "--json")
	if code != ExitOK {
		t.Fatalf("limit exit = %d (stderr %q)", code, stderr)
	}
	if data := decodeData[searchData](t, stdout); data.Total != 0 {
		t.Fatalf("max-bytes matches = %v", data.Matches)
	}

	code, stdout, stderr = runCLI(t, "-c", "search", "secret", dir, "--content", "--json", "--hidden")
	if code != ExitOK {
		t.Fatalf("hidden exit = %d (stderr %q)", code, stderr)
	}
	if data := decodeData[searchData](t, stdout); data.Total == 0 {
		t.Fatal("hidden search returned no matches")
	}

	code, _, stderr = runCLI(t, "-c", "search", "  ", dir)
	if code != ExitUsage {
		t.Fatalf("empty query exit = %d (stderr %q)", code, stderr)
	}
}

func TestInfoHashesAndProbes(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "hello.txt")
	mustWrite(t, file, []byte("hello\n"))
	binary := filepath.Join(dir, "raw.bin")
	mustWrite(t, binary, []byte{0x00, 0x01, 0x02})

	code, stdout, stderr := runCLI(t, "-c", "info", file, "--sha256", "--json")
	if code != ExitOK {
		t.Fatalf("exit = %d (stderr %q)", code, stderr)
	}
	data := decodeData[infoData](t, stdout)
	if len(data.Entries) != 1 {
		t.Fatalf("entries = %d", len(data.Entries))
	}
	entry := data.Entries[0]
	if entry.SHA256 != "5891b5b522d5df086d0ff0b110fbd9d21bb4fc7163af34d08286a2e846f6be03" {
		t.Fatalf("sha256 = %q", entry.SHA256)
	}
	if entry.Content.Kind != "Text" || entry.Content.MIME == "" {
		t.Fatalf("content = %#v", entry.Content)
	}

	code, stdout, stderr = runCLI(t, "-c", "info", binary, "--json")
	if code != ExitOK {
		t.Fatalf("binary exit = %d (stderr %q)", code, stderr)
	}
	if data := decodeData[infoData](t, stdout); data.Entries[0].Content.Kind != "Binary" {
		t.Fatalf("binary kind = %q", data.Entries[0].Content.Kind)
	}

	code, stdout, stderr = runCLI(t, "-c", "info", filepath.Join(dir, "missing"), "--json")
	if code != ExitPartial {
		t.Fatalf("missing exit = %d (stderr %q)", code, stderr)
	}
	if data := decodeData[infoData](t, stdout); len(data.Entries) != 0 {
		t.Fatalf("missing entries = %v", data.Entries)
	}

	code, _, stderr = runCLI(t, "-c", "info")
	if code != ExitUsage {
		t.Fatalf("no path exit = %d (stderr %q)", code, stderr)
	}
}

func TestThemesAndSystemValidation(t *testing.T) {
	code, stdout, stderr := runCLI(t, "-c", "themes", "list", "--json")
	if code != ExitOK {
		t.Fatalf("themes exit = %d (stderr %q)", code, stderr)
	}
	if data := decodeData[themesData](t, stdout); data.Total == 0 {
		t.Fatal("no themes registered")
	}

	code, stdout, stderr = runCLI(t, "-c", "themes", "show", "nord", "--json")
	if code != ExitOK {
		t.Fatalf("show exit = %d (stderr %q)", code, stderr)
	}
	if data := decodeData[themeShowData](t, stdout); data.Name != "nord" || data.Colors.Background == "" {
		t.Fatalf("theme = %#v", data)
	}

	code, _, stderr = runCLI(t, "-c", "themes", "show", "nope")
	if code != ExitRuntime || !strings.Contains(stderr, "unknown theme") {
		t.Fatalf("unknown exit = %d (stderr %q)", code, stderr)
	}

	code, _, stderr = runCLI(t, "-c", "system", "--section", "bogus")
	if code != ExitUsage || !strings.Contains(stderr, "--section") {
		t.Fatalf("section exit = %d (stderr %q)", code, stderr)
	}

	code, stdout, stderr = runCLI(t, "-c", "system", "--section", "host", "--json")
	if code != ExitOK {
		t.Fatalf("host exit = %d (stderr %q)", code, stderr)
	}
	data := decodeData[systemData](t, stdout)
	if data.Host == nil || data.CPU != nil || len(data.Sections) != 1 {
		t.Fatalf("sections = %v host = %v cpu = %v", data.Sections, data.Host, data.CPU)
	}
}

func TestListAndInfoSymlinks(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.txt")
	mustWrite(t, target, []byte("x"))
	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	broken := filepath.Join(dir, "broken.txt")
	if err := os.Symlink(filepath.Join(dir, "missing"), broken); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	code, stdout, stderr := runCLI(t, "-c", "ls", dir, "--json")
	if code != ExitOK {
		t.Fatalf("exit = %d (stderr %q)", code, stderr)
	}
	found := map[string]listEntry{}
	for _, entry := range decodeData[listData](t, stdout).Entries {
		found[entry.Name] = entry
	}
	if !found["link.txt"].Symlink || found["link.txt"].Broken {
		t.Fatalf("link entry = %#v", found["link.txt"])
	}
	if !found["broken.txt"].Symlink || !found["broken.txt"].Broken {
		t.Fatalf("broken entry = %#v", found["broken.txt"])
	}

	code, stdout, stderr = runCLI(t, "-c", "info", broken, "--json")
	if code != ExitOK {
		t.Fatalf("info exit = %d (stderr %q)", code, stderr)
	}
	entry := decodeData[infoData](t, stdout).Entries[0]
	if !entry.Symlink || !entry.SymlinkBroken || entry.SymlinkTarget == "" {
		t.Fatalf("info symlink = %#v", entry)
	}
}

func TestListFromJSONEnvelope(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "one.txt"), []byte("x"))

	envelope := `{"schema":"digo.cli/v1","data":{"root":` + strconvQuote(dir) + `}}`
	code, stdout, stderr := ExecuteWithInput(t, envelope, "-c", "ls", "--from", "-", "--json")
	if code != ExitOK {
		t.Fatalf("exit = %d (stderr %q)", code, stderr)
	}
	data := decodeData[listData](t, stdout)
	if len(data.Entries) != 1 || data.Entries[0].Name != "one.txt" {
		t.Fatalf("entries = %v", data.Entries)
	}
}

func strconvQuote(value string) string {
	data, _ := json.Marshal(value)
	return string(data)
}

// ExecuteWithInput runs the CLI with a specific stdin payload.
func ExecuteWithInput(t *testing.T, input string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Execute(args, strings.NewReader(input), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}
