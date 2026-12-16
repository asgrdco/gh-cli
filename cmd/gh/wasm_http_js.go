//go:build js && wasm

package main

// Register the Fetch transport before gh builds any HTTP client.
// go-gh uses http.DefaultTransport when it is not given one.
import _ "github.com/cli/cli/v2/internal/wasmhttp"
