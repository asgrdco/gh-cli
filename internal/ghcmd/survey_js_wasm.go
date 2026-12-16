//go:build js && wasm

package ghcmd

func configureSurveyColors(bool) {}

func isTerminalInterrupt(error) bool { return false }

func paint(_, text string) string { return text }
