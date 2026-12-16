//go:build js && wasm

package sendtelemetry

import (
	"errors"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// NewCmdSendTelemetry is a hidden command on native builds that posts a
// protobuf telemetry payload. The js/wasm build does not link that stack.
func NewCmdSendTelemetry(_ *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:    "send-telemetry",
		Short:  "Send telemetry event to GitHub",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errors.New("gh send-telemetry is not available in this wasm build")
		},
	}
}
