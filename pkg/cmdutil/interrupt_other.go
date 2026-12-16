//go:build !js || !wasm

package cmdutil

import (
	"errors"

	"github.com/AlecAivazis/survey/v2/terminal"
)

func isTerminalInterrupt(err error) bool {
	return errors.Is(err, terminal.InterruptErr)
}
