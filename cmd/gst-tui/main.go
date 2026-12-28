package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/reecewilliams7/go-security-tools/cmd/gst-tui/tui"
)

// Set at build time via -ldflags "-X main.Version=… -X main.Commit=… -X main.Date=…".
// The -X paths are case-sensitive; keep the Makefile and .goreleaser.yaml in sync.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func main() {
	p := tea.NewProgram(tui.NewModel(Version), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
