//go:build !js || !wasm

package config

import (
	"os"
	"syscall"
)

func terminationSignals() []os.Signal {
	return []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP}
}

func pipeSignal() os.Signal {
	return syscall.SIGPIPE
}
