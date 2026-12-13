package output

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
)

func fixedPrinter(out, errOut *bytes.Buffer, width int, jsonMode bool) *Printer {
	return New(Options{
		Out:      out,
		Err:      errOut,
		JSON:     jsonMode,
		NoColor:  true,
		Progress: "off",
		Now: func() time.Time {
			return time.Date(2026, 12, 13, 12, 34, 56, 0, time.UTC)
		},
		IsTTY: func(io.Writer) bool { return false },
		Width: func(io.Writer) int { return width },
	})
}

func TestEnvelopeGolden(t *testing.T) {
	var out, errOut bytes.Buffer
	printer := fixedPrinter(&out, &errOut, 100, true)
	payload := struct {
		Count int      `json:"count"`
		Paths []string `json:"paths"`
	}{Count: 2, Paths: []string{"/tmp/a", "/tmp/b"}}
	issues := []schema.Issue{{
		Op:      "walk",
		Path:    "/tmp/no",
		Message: "permission denied",
	}}
	if err := printer.Emit("dupes", "/tmp/data", payload, issues); err != nil {
		t.Fatalf("Emit: %v", err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "envelope.golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	if out.String() != string(want) {
		t.Fatalf("envelope mismatch:\n--- got ---\n%s\n--- want ---\n%s", out.String(), want)
	}
	if errOut.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errOut.String())
	}
}

func TestTableFitsNarrowWidth(t *testing.T) {
	var out, errOut bytes.Buffer
	printer := fixedPrinter(&out, &errOut, 24, false)
	err := printer.Table(
		[]string{"Kind", "Path", "Size"},
		[][]string{
			{"duplicate", "/tmp/project/a-very-long-file-name.bin", "1048576"},
			{"duplicate", "/tmp/project/another-long-file-name.bin", "1048576"},
		},
	)
	if err != nil {
		t.Fatalf("Table: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %d, want 3:\n%s", len(lines), out.String())
	}
	for _, line := range lines {
		if width := ansi.StringWidth(line); width > 24 {
			t.Fatalf("line width = %d, want <= 24: %q", width, line)
		}
	}
	if !strings.Contains(lines[0], "Kind") || !strings.Contains(lines[0], "Path") {
		t.Fatalf("header missing: %q", lines[0])
	}
}

func TestTableWideKeepsColumnsAligned(t *testing.T) {
	var out, errOut bytes.Buffer
	printer := fixedPrinter(&out, &errOut, 100, false)
	if err := printer.Table([]string{"Name", "Size"}, [][]string{{"a.bin", "12"}, {"longer.bin", "3"}}); err != nil {
		t.Fatalf("Table: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %d, want 3", len(lines))
	}
	sizeColumn := strings.Index(lines[1], "12")
	if sizeColumn != strings.Index(lines[2], "3") {
		t.Fatalf("size column is not aligned:\n%s", out.String())
	}
}

func TestEmptyTableAndJSONSuppression(t *testing.T) {
	var out, errOut bytes.Buffer
	printer := fixedPrinter(&out, &errOut, 100, false)
	if err := printer.Table([]string{"A"}, nil); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("empty table printed %q", out.String())
	}

	var jsonOut, jsonErr bytes.Buffer
	jsonPrinter := fixedPrinter(&jsonOut, &jsonErr, 100, true)
	if err := jsonPrinter.Table([]string{"A"}, [][]string{{"x"}}); err != nil {
		t.Fatal(err)
	}
	jsonPrinter.Summary("summary")
	jsonPrinter.Notice("notice")
	if jsonOut.Len() != 0 || jsonErr.Len() != 0 {
		t.Fatalf("JSON mode printed human output: %q / %q", jsonOut.String(), jsonErr.String())
	}
}

func TestProgressFollowsTTYAndMode(t *testing.T) {
	var out, errOut bytes.Buffer
	printer := New(Options{
		Out:      &out,
		Err:      &errOut,
		Progress: "auto",
		IsTTY:    func(io.Writer) bool { return false },
		Width:    func(io.Writer) int { return 100 },
	})
	printer.Progress("scanning")
	if errOut.Len() != 0 {
		t.Fatalf("progress on a non-TTY wrote %q", errOut.String())
	}

	errOut.Reset()
	forced := New(Options{
		Out:      &out,
		Err:      &errOut,
		Progress: "on",
		IsTTY:    func(io.Writer) bool { return false },
		Width:    func(io.Writer) int { return 100 },
	})
	forced.Progress("scanning %d", 3)
	if !strings.Contains(errOut.String(), "scanning 3") {
		t.Fatalf("forced progress = %q", errOut.String())
	}
	forced.ProgressDone()
}

func TestFatalEnvelope(t *testing.T) {
	var out, errOut bytes.Buffer
	printer := fixedPrinter(&out, &errOut, 100, true)
	if err := printer.EmitFatal("dupes", io.ErrUnexpectedEOF); err != nil {
		t.Fatalf("EmitFatal: %v", err)
	}
	if !strings.Contains(out.String(), `"fatal": true`) {
		t.Fatalf("fatal envelope missing:\n%s", out.String())
	}
}
