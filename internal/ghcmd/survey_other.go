//go:build !js || !wasm

package ghcmd

import (
	"errors"

	surveyCore "github.com/AlecAivazis/survey/v2/core"
	"github.com/AlecAivazis/survey/v2/terminal"
	"github.com/mgutz/ansi"
)

func configureSurveyColors(colorEnabled bool) {
	if !colorEnabled {
		surveyCore.DisableColor = true
		ansi.DisableColors(true)
		return
	}
	// override survey's poor choice of color
	surveyCore.TemplateFuncsWithColor["color"] = func(style string) string {
		switch style {
		case "white":
			return ansi.ColorCode("default")
		default:
			return ansi.ColorCode(style)
		}
	}
}

func isTerminalInterrupt(err error) bool {
	return errors.Is(err, terminal.InterruptErr)
}

func paint(style, text string) string {
	return ansi.Color(text, style)
}
