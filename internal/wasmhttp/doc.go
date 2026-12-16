//go:build !js || !wasm

// Package wasmhttp is the Fetch transport used by the js/wasm build of gh.
// On other targets this package is empty so `go test ./...` can still list it.
package wasmhttp
