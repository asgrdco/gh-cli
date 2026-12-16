//go:build !js || !wasm

package root

import (
	attestationCmd "github.com/cli/cli/v2/pkg/cmd/attestation"
	codespaceCmd "github.com/cli/cli/v2/pkg/cmd/codespace"
	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func addPlatformCommands(cmd *cobra.Command, f *cmdutil.Factory) {
	cmd.AddCommand(attestationCmd.NewCmdAttestation(f))
	cmd.AddCommand(codespaceCmd.NewCmdCodespace(f))
}
