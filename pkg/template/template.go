//go:build !js || !wasm

package template

import (
	"io"

	ghtemplate "github.com/cli/go-gh/v2/pkg/template"
)

// Template formats JSON with a Go template. On native builds this is go-gh's template.
type Template = ghtemplate.Template

// New initializes a template that writes to w.
func New(w io.Writer, width int, colorEnabled bool) *Template {
	return ghtemplate.New(w, width, colorEnabled)
}
