package cmd

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// RootCmd is the root command for the gst CLI.
var RootCmd = &cobra.Command{
	Use:   "gst",
	Short: "A CLI tool containing various security related functions",
	Long:  "gst (go-security-tools) is a CLI tool containing various security related functions for OAuth2.0, OpenID Connect, and JWK management.",
	// Print just the error on failure, not the usage text.
	SilenceUsage: true,
}

// Execute runs the root command. main exits non-zero if it returns an error.
func Execute(info BuildInfo) error {
	buildInfo = info
	return RootCmd.Execute()
}

func init() {
	viper.SetEnvPrefix("GST")
	replacer := strings.NewReplacer("-", "_")
	viper.SetEnvKeyReplacer(replacer)
	viper.AutomaticEnv()
}
