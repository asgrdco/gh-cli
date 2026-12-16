//go:build js && wasm

package git

import "errors"

// ErrSubprocessUnavailable is returned for every git subprocess in the js/wasm
// build. The Worker isolate cannot exec a git binary. API commands keep
// working; local git operations do not.
var ErrSubprocessUnavailable = errors.New("git subprocesses are not available in this wasm build (no process execution). Commands such as pr checkout, repo clone, and repo sync need a git binary; use the workspace git command for those")

func gitSubprocessError() error {
	return ErrSubprocessUnavailable
}
