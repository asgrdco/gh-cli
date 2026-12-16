//go:build js && wasm

package jq

import (
	"fmt"
	"io"
)

// Evaluate reports that jq expressions are not built into the wasm binary.
// just-bash already provides a jq command, so callers should filter in the shell.
func Evaluate(_ io.Reader, _ io.Writer, expr string) error {
	return unsupported(expr)
}

// EvaluateFormatted reports that jq expressions are not built into the wasm binary.
func EvaluateFormatted(_ io.Reader, _ io.Writer, expr string, _ string, _ bool) error {
	return unsupported(expr)
}

func unsupported(expr string) error {
	return fmt.Errorf("--jq is not available in this wasm build; pipe the JSON to jq instead, for example: gh api ... | jq %q", expr)
}
