//go:build !js || !wasm

package status

import (
	"fmt"
	"io"

	"charm.land/lipgloss/v2"
)

// writeStatusBoard lays the status sections out in two columns.
// Lip Gloss v2 counts the right border within Width, so the left column is one cell wider than halfWidth.
func writeStatusBoard(out io.Writer, halfWidth int, issue, pr, review, mentions, activity string) {
	left := lipgloss.NewStyle().Width(halfWidth + 1).Padding(0).MarginRight(1).BorderRight(true).BorderStyle(lipgloss.NormalBorder())
	right := lipgloss.NewStyle().Width(halfWidth).Padding(0)
	fmt.Fprintln(out, lipgloss.JoinHorizontal(lipgloss.Top, left.Render(issue), right.Render(pr)))
	fmt.Fprintln(out, lipgloss.JoinHorizontal(lipgloss.Top, left.Render(review), right.Render(mentions)))
	fmt.Fprintln(out, activity)
}
