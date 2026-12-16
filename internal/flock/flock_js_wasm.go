//go:build js && wasm

package flock

import (
	"os"
	"sync"
)

// The js/wasm port has no flock syscall. A Worker isolate also has no other
// OS processes, so a process-local mutex is enough to keep config writers in
// this isolate from overlapping.

var (
	wasmLocksMu sync.Mutex
	wasmLocks   = map[string]*sync.Mutex{}
)

// TryLock locks path for this isolate. The returned file is opened so callers
// can read and write through it, matching the unix implementation.
func TryLock(path string) (f *os.File, unlock func(), err error) {
	wasmLocksMu.Lock()
	mu := wasmLocks[path]
	if mu == nil {
		mu = &sync.Mutex{}
		wasmLocks[path] = mu
	}
	wasmLocksMu.Unlock()

	if !mu.TryLock() {
		return nil, nil, ErrLocked
	}
	f, err = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		mu.Unlock()
		return nil, nil, err
	}
	return f, func() {
		_ = f.Close()
		mu.Unlock()
	}, nil
}
