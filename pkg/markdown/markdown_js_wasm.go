//go:build js && wasm

package markdown

// Option is accepted so callers can keep passing WithTheme, WithWrap, and
// WithBaseURL. The js/wasm build does not render markdown: glamour pulls in
// Chroma's lexer tables, which are most of the wasm data section.
type Option struct{}

// WithoutIndentation is a no-op on js/wasm.
func WithoutIndentation() Option { return Option{} }

// WithWrap is a no-op on js/wasm.
func WithWrap(int) Option { return Option{} }

// WithTheme is a no-op on js/wasm.
func WithTheme(string) Option { return Option{} }

// WithBaseURL is a no-op on js/wasm.
func WithBaseURL(string) Option { return Option{} }

// Render returns the markdown source unchanged.
func Render(text string, _ ...Option) (string, error) {
	return text, nil
}
