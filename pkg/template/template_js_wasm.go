//go:build js && wasm

package template

import (
	"errors"
	"io"
)

// errUnavailable is returned when a Go template was actually provided.
// An empty template is the default for gh api and must stay a no-op so plain
// JSON output does not link go-gh's template package, sprig, or html/template.
var errUnavailable = errors.New("--template is not available in this wasm build; pipe the JSON to jq instead, for example: gh pr list --json number,title | jq -r '.[] | \"#\\(.number) \\(.title)\"'")

// Template is the wasm stand-in for go-gh's template executor.
type Template struct{}

// New returns an empty template. Formatting is not applied until Parse sees a template string.
func New(io.Writer, int, bool) *Template {
	return &Template{}
}

// Parse accepts the empty template gh api installs when --template was not passed.
// Any other template string is rejected.
func (t *Template) Parse(tmpl string) error {
	if tmpl != "" {
		return errUnavailable
	}
	return nil
}

// Execute rejects template rendering.
func (t *Template) Execute(io.Reader) error {
	return errUnavailable
}

// Flush is a no-op. Native templates use it to finish a table; the wasm build has no table renderer here.
func (t *Template) Flush() error {
	return nil
}
