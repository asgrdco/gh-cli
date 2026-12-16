//go:build js && wasm

package extension

import (
	"errors"
	"net/http"

	"github.com/cli/cli/v2/git"
	"github.com/cli/cli/v2/internal/browser"
	"github.com/cli/cli/v2/internal/gh"
	"github.com/cli/cli/v2/pkg/extensions"
	"github.com/cli/cli/v2/pkg/iostreams"
	"github.com/spf13/cobra"
)

// ErrBrowseUnavailable is returned by `gh extension browse` in the js/wasm build.
// The interactive UI is bubbletea, which does not compile to js/wasm.
var ErrBrowseUnavailable = errors.New("gh extension browse is not available in this wasm build (interactive UI). Use gh extension search, install, and remove")

func newExtensionBrowseCmd(
	io *iostreams.IOStreams,
	br browser.Browser,
	config func() (gh.Config, error),
	httpClient func() (*http.Client, error),
	m extensions.ExtensionManager,
	gc *git.Client,
) *cobra.Command {
	return &cobra.Command{
		Use:   "browse",
		Short: "Enter a UI for browsing, adding, and removing extensions",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return ErrBrowseUnavailable
		},
	}
}
