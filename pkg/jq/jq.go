//go:build !js || !wasm

package jq

import (
	"io"

	ghjq "github.com/cli/go-gh/v2/pkg/jq"
)

// Evaluate evaluates a jq expression against input and writes it to output.
func Evaluate(input io.Reader, output io.Writer, expr string) error {
	return ghjq.Evaluate(input, output, expr)
}

// EvaluateFormatted evaluates a jq expression with indentation and color.
func EvaluateFormatted(input io.Reader, output io.Writer, expr string, indent string, colorize bool) error {
	return ghjq.EvaluateFormatted(input, output, expr, indent, colorize)
}
