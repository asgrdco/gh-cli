//go:build js && wasm

package status

import (
	"fmt"
	"io"
)

// writeStatusBoard prints each section in full. The two-column lipgloss layout
// is not used: lipgloss and its terminal style tables are a large share of the
// wasm binary, and a Worker shell does not need side-by-side columns.
func writeStatusBoard(out io.Writer, _ int, issue, pr, review, mentions, activity string) {
	for _, section := range []string{issue, pr, review, mentions, activity} {
		fmt.Fprintln(out, section)
	}
}
