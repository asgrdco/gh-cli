//go:build !js || !wasm

package authflow

import "github.com/atotto/clipboard"

func writeClipboard(s string) error {
	return clipboard.WriteAll(s)
}
