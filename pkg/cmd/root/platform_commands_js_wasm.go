//go:build js && wasm

package root

import (
	"errors"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func addPlatformCommands(cmd *cobra.Command, _ *cmdutil.Factory) {
	cmd.AddCommand(unsupportedCommand(
		"attestation",
		[]string{"at"},
		"Work with artifact attestations",
		errors.New("gh attestation is not available in this wasm build (sigstore and in-toto do not compile to js/wasm)"),
	))
	cmd.AddCommand(unsupportedCommand(
		"codespace",
		[]string{"cs"},
		"Connect to and manage codespaces",
		errors.New("gh codespace is not available in this wasm build (no SSH, dev tunnels, or interactive terminal)"),
	))
}

func unsupportedCommand(use string, aliases []string, short string, err error) *cobra.Command {
	return &cobra.Command{
		Use:     use,
		Short:   short,
		Aliases: aliases,
		GroupID: "core",
		RunE: func(cmd *cobra.Command, args []string) error {
			return err
		},
	}
}
