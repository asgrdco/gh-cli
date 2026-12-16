//go:build js && wasm

package release

import (
	"errors"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func verifyCommands(_ *cmdutil.Factory) []*cobra.Command {
	unavailable := errors.New("release attestation verification is not available in this wasm build (sigstore and in-toto do not compile to js/wasm)")
	return []*cobra.Command{
		{
			Use:   "verify [<tag>]",
			Short: "Verify the attestation for a release",
			RunE: func(cmd *cobra.Command, args []string) error {
				return unavailable
			},
		},
		{
			Use:   "verify-asset [<tag>] <file-path>",
			Short: "Verify that a given asset originated from a specific release",
			RunE: func(cmd *cobra.Command, args []string) error {
				return unavailable
			},
		},
	}
}
