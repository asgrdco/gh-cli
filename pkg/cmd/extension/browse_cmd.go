//go:build !js || !wasm

package extension

import (
	"errors"
	gio "io"
	"net/http"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/cli/cli/v2/api"
	"github.com/cli/cli/v2/git"
	"github.com/cli/cli/v2/internal/browser"
	"github.com/cli/cli/v2/internal/featuredetection"
	"github.com/cli/cli/v2/internal/gh"
	"github.com/cli/cli/v2/pkg/cmd/extension/browse"
	"github.com/cli/cli/v2/pkg/extensions"
	"github.com/cli/cli/v2/pkg/iostreams"
	"github.com/cli/cli/v2/pkg/search"
	"github.com/spf13/cobra"
)

func newExtensionBrowseCmd(
	io *iostreams.IOStreams,
	br browser.Browser,
	config func() (gh.Config, error),
	httpClient func() (*http.Client, error),
	m extensions.ExtensionManager,
	gc *git.Client,
) *cobra.Command {
	var debug bool
	var singleColumn bool
	cmd := &cobra.Command{
		Use:   "browse",
		Short: "Enter a UI for browsing, adding, and removing extensions",
		Long: heredoc.Docf(`
			This command will take over your terminal and run a fully interactive
			interface for browsing, adding, and removing gh extensions. A terminal
			width greater than 100 columns is recommended. Narrow terminals
			automatically use a single-column layout.

			To learn how to control this interface, press %[1]s?%[1]s after running to see
			the help text.

			Press %[1]sq%[1]s to quit.

			Running this command with %[1]s--single-column%[1]s should make this command
			more intelligible for users who rely on assistive technology like screen
			readers or high zoom.

			For a more traditional way to discover extensions, see:

				gh ext search

			along with %[1]sgh ext install%[1]s, %[1]sgh ext remove%[1]s, and %[1]sgh repo view%[1]s.
		`, "`"),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !io.CanPrompt() {
				return errors.New("this command runs an interactive UI and needs to be run in a terminal")
			}
			cfg, err := config()
			if err != nil {
				return err
			}
			host, _ := cfg.Authentication().DefaultHost()
			client, err := httpClient()
			if err != nil {
				return err
			}

			detector := featuredetection.NewDetector(client, host)
			searcher := search.NewSearcher(api.NewCachedHTTPClient(client, time.Hour*24), host, detector)

			gc.Stderr = gio.Discard

			opts := browse.ExtBrowseOpts{
				Cmd:          cmd,
				IO:           io,
				Browser:      br,
				Searcher:     searcher,
				Em:           m,
				Client:       client,
				Cfg:          cfg,
				Debug:        debug,
				SingleColumn: singleColumn,
			}

			return browse.ExtBrowse(opts)
		},
	}
	cmd.Flags().BoolVar(&debug, "debug", false, "Log to /tmp/extBrowse-*")
	cmd.Flags().BoolVarP(&singleColumn, "single-column", "s", false, "Render TUI with only one column of text")
	return cmd
}
