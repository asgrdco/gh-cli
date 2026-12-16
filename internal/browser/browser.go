package browser

import (
	"io"
)

type Browser interface {
	Browse(string) error
}

func New(launcher string, stdout, stderr io.Writer) Browser {
	return newBrowser(launcher, stdout, stderr)
}
