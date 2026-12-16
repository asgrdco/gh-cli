//go:build js && wasm

package surveyext

import (
	"errors"
	"io"
	"path/filepath"
)

// ErrEditorUnavailable is returned by Edit in the js/wasm build.
// There is no process to launch $EDITOR, and survey's editor prompt does not compile.
var ErrEditorUnavailable = errors.New("launching an editor is not available in this wasm build; pass --body or --body-file")

// Edit refuses to open an external editor.
func Edit(editorCommand, fn, initialValue string, stdin io.Reader, stdout, stderr io.Writer) (string, error) {
	return "", ErrEditorUnavailable
}

// EditorName returns the base name of editorCommand for help text.
func EditorName(editorCommand string) string {
	if editorCommand == "" {
		return "editor"
	}
	return filepath.Base(editorCommand)
}
