package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// BuildInfo describes the running binary. It is injected into package main at
// build time and handed to Execute.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

var buildInfo = BuildInfo{Version: "dev", Commit: "none", Date: "unknown"}

func init() {
	RootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Shows the gst version",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Printf("gst version: %s (commit %s, built %s)\n", buildInfo.Version, buildInfo.Commit, buildInfo.Date)
	},
}
