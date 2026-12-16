//go:build !js || !wasm

package browser

import (
	"io"

	ghBrowser "github.com/cli/go-gh/v2/pkg/browser"
)

func newBrowser(launcher string, stdout, stderr io.Writer) Browser {
	return ghBrowser.New(launcher, stdout, stderr)
}
