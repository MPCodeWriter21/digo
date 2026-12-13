package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// pathArgument resolves the single scan root from the positional argument or
// from --from. An empty argument means the working directory.
func (a *App) pathArgument(cmdName string, args []string) (string, error) {
	if len(args) > 1 {
		return "", usagef("%s accepts at most one path", cmdName)
	}
	if len(args) == 1 {
		if a.flags.From != "" || a.flags.Null {
			return "", usagef("%s takes a path argument or --from, not both", cmdName)
		}
		return args[0], nil
	}
	if a.flags.From == "" && !a.flags.Null {
		return ".", nil
	}
	paths, err := a.readInputPaths()
	if err != nil {
		return "", err
	}
	switch len(paths) {
	case 0:
		return "", usagef("no paths on stdin")
	case 1:
		return paths[0], nil
	default:
		return "", usagef("%s expects one root path, got %d", cmdName, len(paths))
	}
}

// readInputPaths reads paths from --from or NUL-separated stdin.
func (a *App) readInputPaths() ([]string, error) {
	if a.flags.Null {
		return readPathStream(a.in, true)
	}
	if a.flags.From == "" {
		return nil, nil
	}
	if a.flags.From == "-" {
		return readPathStream(a.in, false)
	}
	expanded, err := filepath.Abs(a.flags.From)
	if err != nil {
		return nil, usagef("resolve --from: %v", err)
	}
	file, err := os.Open(expanded)
	if err != nil {
		return nil, usagef("open --from %s: %v", a.flags.From, err)
	}
	defer func() { _ = file.Close() }()
	return readPathStream(file, false)
}

// readPathStream accepts a JSON envelope, a JSON string array, or newline or
// NUL separated paths. JSON documents are detected by their first byte.
func readPathStream(reader io.Reader, nul bool) ([]string, error) {
	if nul {
		return splitPaths(readAll(reader), "\x00"), nil
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, runtimef("read paths: %v", err)
	}
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		if paths, ok := decodePathJSON([]byte(trimmed)); ok {
			return paths, nil
		}
	}
	return splitPaths(string(data), "\n"), nil
}

func readAll(reader io.Reader) string {
	if reader == nil {
		return ""
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return ""
	}
	return string(data)
}

func splitPaths(text, separator string) []string {
	parts := strings.Split(text, separator)
	paths := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		paths = append(paths, part)
	}
	return paths
}

// decodePathJSON extracts paths from a JSON document. It understands the
// digo.cli envelope, a bare string array, and arrays of objects with a "path"
// field. Unknown shapes report false so the text is retried as a path list.
func decodePathJSON(data []byte) ([]string, bool) {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, false
	}
	paths := make([]string, 0)
	collectPaths(raw, &paths)
	if len(paths) == 0 {
		return nil, false
	}
	return paths, true
}

func collectPaths(value any, paths *[]string) {
	switch typed := value.(type) {
	case string:
		*paths = append(*paths, typed)
	case []any:
		for _, item := range typed {
			collectPaths(item, paths)
		}
	case map[string]any:
		for _, key := range []string{"paths", "selected", "data", "root"} {
			if nested, ok := typed[key]; ok {
				before := len(*paths)
				collectPaths(nested, paths)
				if len(*paths) > before {
					return
				}
			}
		}
		if path, ok := typed["path"].(string); ok {
			*paths = append(*paths, path)
		}
	}
}
