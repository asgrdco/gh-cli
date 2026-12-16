//go:build js && wasm

package config

import (
	"os"
	"syscall"
)

// js/wasm's syscall package has SIGTERM but not SIGHUP or SIGPIPE.
// A Worker isolate also has no terminal hangup and no broken-pipe signal.

func terminationSignals() []os.Signal {
	return []os.Signal{os.Interrupt, syscall.SIGTERM}
}

func pipeSignal() os.Signal {
	return nil
}
