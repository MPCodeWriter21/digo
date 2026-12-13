package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/MPCodeWriter21/digo-tui/internal/analyzer"
	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
	"github.com/MPCodeWriter21/digo-tui/internal/config"
)

func TestParseRuleFlags(t *testing.T) {
	rules, err := parseRuleFlags([]string{
		"size-samples@4096,full-hash",
		"media-name-fuzzy@0.9,name",
	})
	if err != nil {
		t.Fatalf("parseRuleFlags: %v", err)
	}
	if len(rules.Groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(rules.Groups))
	}
	first := rules.Groups[0].Clauses
	if len(first) != 2 || first[0].Type != analyzer.ClauseSizeSamples || first[0].SampleSize != 4096 {
		t.Fatalf("first group = %#v", first)
	}
	if first[1].Type != analyzer.ClauseFullHash {
		t.Fatalf("second clause = %#v", first[1])
	}
	second := rules.Groups[1].Clauses
	if len(second) != 2 || second[0].FuzzyThreshold != 0.9 {
		t.Fatalf("second group = %#v", second)
	}

	if _, err := parseRuleFlags([]string{"size@10"}); err == nil {
		t.Fatal("size@10 was accepted")
	}
	if _, err := parseRuleFlags([]string{"media-name-fuzzy@2"}); err == nil {
		t.Fatal("threshold 2 was accepted")
	}
	if _, err := parseRuleFlags([]string{"nope"}); err == nil {
		t.Fatal("unknown clause was accepted")
	}
}

func TestLoadRulesFile(t *testing.T) {
	dir := t.TempDir()
	tomlPath := filepath.Join(dir, "rules.toml")
	tomlBody := `[[rules]]
[[rules.clauses]]
type = "size"
[[rules.clauses]]
type = "full-hash"

[[rules]]
[[rules.clauses]]
type = "size-samples"
sample_bytes = 2048
`
	if err := os.WriteFile(tomlPath, []byte(tomlBody), 0o644); err != nil {
		t.Fatal(err)
	}
	rules, err := loadRulesFile(tomlPath)
	if err != nil {
		t.Fatalf("TOML rules: %v", err)
	}
	if len(rules.Groups) != 2 || rules.Groups[0].Clauses[1].Type != analyzer.ClauseFullHash {
		t.Fatalf("rules = %#v", rules)
	}
	if rules.Groups[1].Clauses[0].SampleSize != 2048 {
		t.Fatalf("sample size = %d", rules.Groups[1].Clauses[0].SampleSize)
	}

	jsonPath := filepath.Join(dir, "rules.json")
	jsonBody := `{"duplicates":{"rules":[{"clauses":[{"type":"name"}]}]}}`
	if err := os.WriteFile(jsonPath, []byte(jsonBody), 0o644); err != nil {
		t.Fatal(err)
	}
	rules, err = loadRulesFile(jsonPath)
	if err != nil {
		t.Fatalf("JSON rules: %v", err)
	}
	if len(rules.Groups) != 1 || rules.Groups[0].Clauses[0].Type != analyzer.ClauseName {
		t.Fatalf("rules = %#v", rules)
	}
}

func TestSelectRemovalsPolicies(t *testing.T) {
	early := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	late := early.Add(24 * time.Hour)
	result := analyzer.DuplicateResult{Groups: []analyzer.DuplicateGroup{{
		Size: 10,
		Files: []analyzer.DuplicateFile{
			{Path: "/data/bb.txt", RelPath: "bb.txt", Name: "bb.txt", Size: 10, ModTime: late},
			{Path: "/data/a.txt", RelPath: "a.txt", Name: "a.txt", Size: 10, ModTime: early},
			{Path: "/data/very-long-name.txt", RelPath: "very-long-name.txt", Name: "very-long-name.txt", Size: 10, ModTime: early},
		},
	}}}

	tests := map[KeepPolicy]string{
		KeepFirst:        "bb.txt,very-long-name.txt",
		KeepLast:         "a.txt,bb.txt",
		KeepNewest:       "a.txt,very-long-name.txt",
		KeepOldest:       "bb.txt,very-long-name.txt",
		KeepShortest:     "bb.txt,very-long-name.txt",
		KeepShortestName: "bb.txt,very-long-name.txt",
		KeepLongestName:  "a.txt,bb.txt",
	}
	for policy, want := range tests {
		selected := selectRemovals(result, policy)
		got := make([]string, 0, len(selected))
		for _, item := range selected {
			got = append(got, filepath.Base(item.Path))
		}
		if strings.Join(got, ",") != want {
			t.Fatalf("%s removed %v, want %s", policy, got, want)
		}
	}
}

func TestReadPathStream(t *testing.T) {
	paths, err := readPathStream(strings.NewReader("a\n\nb\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(paths, ",") != "a,b" {
		t.Fatalf("paths = %v", paths)
	}

	envelope := `{"schema":"digo.cli/v1","data":{"paths":["/x","/y"]},"errors":[]}`
	paths, err = readPathStream(strings.NewReader(envelope), false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(paths, ",") != "/x,/y" {
		t.Fatalf("paths = %v", paths)
	}

	paths, err = readPathStream(strings.NewReader("a\x00b\x00"), true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(paths, ",") != "a,b" {
		t.Fatalf("paths = %v", paths)
	}
}

func TestStatsSort(t *testing.T) {
	stats := []analyzer.TypeStat{
		{Extension: "go", Count: 2, Bytes: 100},
		{Extension: "txt", Count: 5, Bytes: 10},
	}
	sortTypeStats(stats, "count")
	if stats[0].Extension != "txt" {
		t.Fatalf("count sort = %#v", stats)
	}
	sortTypeStats(stats, "size")
	if stats[0].Extension != "go" {
		t.Fatalf("size sort = %#v", stats)
	}
	sortTypeStats(stats, "name")
	if stats[0].Extension != "go" {
		t.Fatalf("name sort = %#v", stats)
	}
}

func TestAnalysisCommandsOnFixture(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "duplicate")
	write("b.txt", "duplicate")
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join("sub", "c.log"), "other")

	code, stdout, stderr := runCLI(t, "-c", "dupes", dir, "--min-size", "0", "--json", "--keep", "first")
	if code != ExitOK {
		t.Fatalf("dupes exit = %d (stderr %q)", code, stderr)
	}
	var envelope struct {
		Data dupesData `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("decode: %v\n%s", err, stdout)
	}
	if envelope.Data.GroupCount != 1 || len(envelope.Data.Selected) != 1 {
		t.Fatalf("data = %#v", envelope.Data)
	}
	if filepath.Base(envelope.Data.Selected[0].Path) != "b.txt" {
		t.Fatalf("selected = %#v", envelope.Data.Selected)
	}

	code, stdout, _ = runCLI(t, "-c", "stats", dir, "--json")
	if code != ExitOK {
		t.Fatalf("stats exit = %d", code)
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("decode stats: %v", err)
	}

	code, stdout, _ = runCLI(t, "-c", "temp", dir, "--json")
	if code != ExitOK {
		t.Fatalf("temp exit = %d", code)
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("decode temp: %v", err)
	}

	code, stdout, _ = runCLI(t, "-c", "size", dir, "--json")
	if code != ExitOK {
		t.Fatalf("size exit = %d", code)
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("decode size: %v", err)
	}
}

func TestRuleStrategyConflict(t *testing.T) {
	dir := t.TempDir()
	code, _, stderr := runCLI(t, "-c", "dupes", dir, "--strategy", "name", "--rule", "size")
	if code != ExitUsage {
		t.Fatalf("exit = %d, want %d", code, ExitUsage)
	}
	if !strings.Contains(stderr, "cannot be combined") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestDuplicateOptionsMapping(t *testing.T) {
	cfg := config.Defaults()
	cfg.Duplicates.Strategy = config.StrategyName
	cfg.Duplicates.Scope = string(analyzer.DuplicateScopeDirectories)
	cfg.Duplicates.MinSize = 100
	cfg.Duplicates.SampleBytes = 512
	cfg.Duplicates.FuzzyThreshold = 0.5
	cfg.Duplicates.MediaFuzzy = true
	cfg.Duplicates.CrossExtension = false

	var dup duplicateFlags
	command := &cobra.Command{Use: "probe"}
	dup.bind(command.Flags())
	args := []string{
		"--strategy", "media-name",
		"--scope", "both",
		"--min-size", "2048",
		"--sample-bytes", "1KiB",
		"--fuzzy-threshold", "0.75",
		"--media-token", "director's-cut",
		"--cross-extension",
	}
	if err := command.Flags().Parse(args); err != nil {
		t.Fatal(err)
	}
	app := &App{flags: GlobalFlags{Hidden: true}}
	options, rules, label, err := app.duplicateOptions(command, Runtime{
		Root:   "/data",
		Config: cfg,
	}, &dup)
	if err != nil {
		t.Fatalf("duplicateOptions: %v", err)
	}
	if options.Strategy != analyzer.DuplicateByMediaNameFuzzy || label != string(analyzer.DuplicateByMediaNameFuzzy) {
		t.Fatalf("strategy = %q, label = %q", options.Strategy, label)
	}
	if options.Scope != analyzer.DuplicateScopeBoth {
		t.Fatalf("scope = %q", options.Scope)
	}
	if options.MinSize != 2048 || options.SampleSize != 1024 {
		t.Fatalf("min/sample = %d/%d", options.MinSize, options.SampleSize)
	}
	if options.FuzzyThreshold != 0.75 {
		t.Fatalf("fuzzy = %v", options.FuzzyThreshold)
	}
	if options.MediaRequireSameExtension {
		t.Fatal("cross-extension did not clear the same-extension requirement")
	}
	if len(options.MediaTokens) != 1 || options.MediaTokens[0] != "director's-cut" {
		t.Fatalf("tokens = %v", options.MediaTokens)
	}
	if rules.Empty() {
		t.Fatal("legacy rules are empty")
	}
}

func TestTempOptionsMapping(t *testing.T) {
	cfg := config.Defaults()
	cfg.Temp.Patterns = []string{"*.cfg"}
	var temp tempFlags
	command := &cobra.Command{Use: "probe"}
	temp.bind(command.Flags())
	if err := command.Flags().Parse([]string{"--pattern", "*.tmp", "--no-builtin-patterns"}); err != nil {
		t.Fatal(err)
	}
	app := &App{}
	options := app.tempOptions(command, Runtime{Root: "/data", Config: cfg}, &temp)
	if options.UseBuiltinPatterns {
		t.Fatal("built-in patterns were not disabled")
	}
	if len(options.Patterns) != 1 || options.Patterns[0] != "*.tmp" {
		t.Fatalf("patterns = %v", options.Patterns)
	}
}

func TestStatsSizeBounds(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "big.txt"), bytes.Repeat([]byte("x"), 100), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "small.txt"), bytes.Repeat([]byte("x"), 5), 0o644); err != nil {
		t.Fatal(err)
	}

	decode := func(args ...string) statsData {
		t.Helper()
		code, stdout, stderr := runCLI(t, args...)
		if code != ExitOK {
			t.Fatalf("exit = %d (stderr %q)", code, stderr)
		}
		var envelope struct {
			Data statsData `json:"data"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("decode: %v\n%s", err, stdout)
		}
		return envelope.Data
	}

	if data := decode("-c", "stats", dir, "--json", "--min-file-size", "50"); data.Files != 1 {
		t.Fatalf("min bound files = %d, want 1", data.Files)
	}
	if data := decode("-c", "stats", dir, "--json", "--max-file-size", "50"); data.Files != 1 {
		t.Fatalf("max bound files = %d, want 1", data.Files)
	}
}

// ---------------------------------------------------------------------------
// Golden payloads

func writeGolden(t *testing.T, name string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	path := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if !bytes.Equal(data, want) {
		t.Fatalf("%s mismatch:\n--- got ---\n%s\n--- want ---\n%s", name, data, want)
	}
}

func fixedEnvelope(command string, data any) schema.Envelope {
	return schema.Envelope{
		Schema:      schema.Version,
		Command:     command,
		GeneratedAt: "2026-12-13T12:34:56Z",
		Root:        "/data",
		Data:        data,
		Errors:      []schema.Issue{},
	}
}

func TestGoldenDupes(t *testing.T) {
	result := analyzer.DuplicateResult{
		Files:      4,
		Candidates: 2,
		Bytes:      20,
		Groups: []analyzer.DuplicateGroup{{
			Size:   10,
			Wasted: 10,
			Files: []analyzer.DuplicateFile{
				{Path: "/data/a.txt", RelPath: "a.txt", Name: "a.txt", Size: 10},
				{Path: "/data/b.txt", RelPath: "b.txt", Name: "b.txt", Size: 10},
			},
		}},
	}
	data := duplicateData(result, "size-samples", analyzer.DuplicateRules{}, KeepFirst)
	writeGolden(t, "dupes.golden.json", fixedEnvelope("dupes", data))
}

func TestGoldenTemp(t *testing.T) {
	data := tempData{
		Items: 1,
		Bytes: 2,
		Groups: []tempGroupData{{
			Category: string(analyzer.TempPatternFiles),
			Label:    analyzer.TempPatternFiles.Label(),
			Bytes:    2,
			Items: []tempItemData{{
				Path: "/data/a.bak", RelPath: "a.bak", Name: "a.bak", Size: 2, Pattern: "*.bak",
			}},
		}},
	}
	writeGolden(t, "temp.golden.json", fixedEnvelope("temp", data))
}

func TestGoldenStats(t *testing.T) {
	stats := []analyzer.TypeStat{
		{Extension: "txt", Count: 2, Bytes: 10, CountPercent: 50, SizePercent: 25},
		{Extension: "log", Count: 1, Bytes: 30, CountPercent: 25, SizePercent: 75},
	}
	data := statsData{Files: 3, Bytes: 40, Types: typeEntries(stats), Sort: "size"}
	writeGolden(t, "stats.golden.json", fixedEnvelope("stats", data))
}

func TestGoldenOverview(t *testing.T) {
	data := overviewData{
		Files:       3,
		Directories: 1,
		Bytes:       40,
		DurationMS:  12,
		Types: typeEntries([]analyzer.TypeStat{
			{Extension: "txt", Count: 2, Bytes: 10, CountPercent: 66.67, SizePercent: 25},
			{Extension: "log", Count: 1, Bytes: 30, CountPercent: 33.33, SizePercent: 75},
		}),
		TypeTotal: 2,
		Largest: []fileEntry{
			{Path: "/data/a.log", RelPath: "a.log", Name: "a.log", Size: 30},
		},
		Duplicates: duplicateSummary{Strategy: "size-samples", Groups: 1, Files: 2, Bytes: 20, Wasted: 10},
		Temp: tempSummary{
			Items: 1, Bytes: 2, Groups: 1, Patterns: 1,
		},
		Specials: []specialEntry{
			{Path: "/data/.git", RelPath: ".git", Kind: "git", Label: "Git repository", Bytes: 4},
		},
		SpecialTotal: 1,
	}
	writeGolden(t, "overview.golden.json", fixedEnvelope("overview", data))
}
