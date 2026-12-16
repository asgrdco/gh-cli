//go:build js && wasm

package browser

import (
	"fmt"
	"io"
)

// ErrUnavailable is returned by Browse in the js/wasm build.
// A Worker isolate cannot launch a graphical browser or an OAuth device flow.
var ErrUnavailable = fmt.Errorf("opening a browser is not available in this wasm build; set GH_TOKEN (or GH_ENTERPRISE_TOKEN) instead of using gh auth login")

type unavailableBrowser struct{}

func newBrowser(string, io.Writer, io.Writer) Browser {
	return unavailableBrowser{}
}

func (unavailableBrowser) Browse(url string) error {
	return fmt.Errorf("%w (%s)", ErrUnavailable, url)
}
