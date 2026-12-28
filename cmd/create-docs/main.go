package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra/doc"

	cmds "github.com/reecewilliams7/go-security-tools/cmd/gst/cmd"
)

func main() {
	if err := doc.GenMarkdownTree(cmds.RootCmd, "./docs"); err != nil {
		fmt.Fprintf(os.Stderr, "generating docs: %v\n", err)
		os.Exit(1)
	}
}
