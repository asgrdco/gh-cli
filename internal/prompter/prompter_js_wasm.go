//go:build js && wasm

package prompter

import (
	"errors"

	"github.com/cli/cli/v2/pkg/iostreams"
)

// ErrUnavailable is returned for every prompt in the js/wasm build.
// The Worker shell has no terminal, and the interactive prompter stack
// (survey, huh, bubbletea) does not compile to js/wasm.
var ErrUnavailable = errors.New("interactive prompts are not available in this wasm build; pass flags instead of answering prompts")

// New returns a prompter whose methods all fail with ErrUnavailable.
func New(editorCmd string, io *iostreams.IOStreams) Prompter {
	return unavailablePrompter{}
}

type unavailablePrompter struct{}

func (unavailablePrompter) Select(string, string, []string) (int, error) {
	return 0, ErrUnavailable
}

func (unavailablePrompter) MultiSelect(string, []string, []string) ([]int, error) {
	return nil, ErrUnavailable
}

func (unavailablePrompter) MultiSelectWithSearch(string, string, []string, []string, func(string) MultiSelectSearchResult) ([]string, error) {
	return nil, ErrUnavailable
}

func (unavailablePrompter) Input(string, string) (string, error) { return "", ErrUnavailable }

func (unavailablePrompter) Password(string) (string, error) { return "", ErrUnavailable }

func (unavailablePrompter) Confirm(string, bool) (bool, error) { return false, ErrUnavailable }

func (unavailablePrompter) AuthToken() (string, error) { return "", ErrUnavailable }

func (unavailablePrompter) ConfirmDeletion(string) error { return ErrUnavailable }

func (unavailablePrompter) InputHostname() (string, error) { return "", ErrUnavailable }

func (unavailablePrompter) MarkdownEditor(string, string, bool) (string, error) {
	return "", ErrUnavailable
}
