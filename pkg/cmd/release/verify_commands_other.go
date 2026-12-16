//go:build !js || !wasm

package release

import (
	cmdVerify "github.com/cli/cli/v2/pkg/cmd/release/verify"
	cmdVerifyAsset "github.com/cli/cli/v2/pkg/cmd/release/verify-asset"
	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func verifyCommands(f *cmdutil.Factory) []*cobra.Command {
	return []*cobra.Command{
		cmdVerify.NewCmdVerify(f, nil),
		cmdVerifyAsset.NewCmdVerifyAsset(f, nil),
	}
}
