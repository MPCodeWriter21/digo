// Package schema defines the stable JSON contract printed by `--json`.
package schema

// Version is the schema identifier emitted in every JSON document. Changes
// within one version are additive; a breaking change requires a new version.
const Version = "digo.cli/v1"

// Envelope is the single document printed by every --json command.
type Envelope struct {
	Schema      string  `json:"schema"`
	Command     string  `json:"command"`
	GeneratedAt string  `json:"generated_at"`
	Root        string  `json:"root,omitempty"`
	Data        any     `json:"data"`
	Errors      []Issue `json:"errors"`
}

// Issue is a non-fatal problem or a fatal command error.
type Issue struct {
	Op      string `json:"op,omitempty"`
	Path    string `json:"path,omitempty"`
	Message string `json:"message"`
	Fatal   bool   `json:"fatal,omitempty"`
}

// VersionData is the payload of the version command.
type VersionData struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}
