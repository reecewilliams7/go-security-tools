package tui

import (
	"os"

	"github.com/atotto/clipboard"
	"github.com/aymanbagabas/go-osc52/v2"
)

// clipboardFunc copies text and reports whether the copy is known to have worked.
type clipboardFunc func(text string) bool

// copyToClipboard uses two routes. The OSC 52 escape sequence reaches the
// clipboard of the machine the terminal runs on, even over SSH or from a
// container, but terminals never confirm it. The system clipboard does confirm,
// but over SSH it would be the clipboard of the wrong machine.
func copyToClipboard(text string) bool {
	_, _ = osc52.New(text).WriteTo(os.Stdout) // best effort: nothing confirms it anyway
	if os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != "" {
		return false
	}
	return clipboard.WriteAll(text) == nil
}
