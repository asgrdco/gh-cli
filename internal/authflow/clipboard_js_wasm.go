//go:build js && wasm

package authflow

import "errors"

// ErrClipboardUnavailable is returned when a device flow tries to copy a
// one-time code. The js/wasm clipboard package does not build, and a Worker
// has no OS clipboard.
var ErrClipboardUnavailable = errors.New("clipboard is not available in this wasm build; copy the one-time code from the output")

func writeClipboard(string) error {
	return ErrClipboardUnavailable
}
