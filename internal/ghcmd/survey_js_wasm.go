//go:build js && wasm

package ghcmd

import "github.com/mgutz/ansi"

func configureSurveyColors(colorEnabled bool) {
	if !colorEnabled {
		ansi.DisableColors(true)
	}
}

func isTerminalInterrupt(error) bool { return false }
