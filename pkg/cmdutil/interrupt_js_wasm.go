//go:build js && wasm

package cmdutil

func isTerminalInterrupt(error) bool { return false }
