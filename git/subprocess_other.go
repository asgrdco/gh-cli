//go:build !js || !wasm

package git

func gitSubprocessError() error { return nil }
