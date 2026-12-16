//go:build js && wasm

package telemetry

import "syscall"

// detachAttrs is unused on js/wasm: the isolate cannot start a child process,
// and syscall.SysProcAttr has no Setpgid field.
func detachAttrs() *syscall.SysProcAttr {
	return nil
}
