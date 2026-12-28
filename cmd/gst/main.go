package main

import (
	"os"

	"github.com/reecewilliams7/go-security-tools/cmd/gst/cmd"
)

// Set at build time via -ldflags "-X main.Version=… -X main.Commit=… -X main.Date=…".
// The -X paths are case-sensitive; keep the Makefile and .goreleaser.yaml in sync.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func main() {
	// Cobra has already printed the error to stderr.
	if err := cmd.Execute(cmd.BuildInfo{Version: Version, Commit: Commit, Date: Date}); err != nil {
		os.Exit(1)
	}
}
