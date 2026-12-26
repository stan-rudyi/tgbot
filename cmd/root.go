package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// appVersion is overridden at build time:
//
//	-ldflags "-X github.com/stan-rudyi/cloud-native-devops/cmd.appVersion=<version>"
var appVersion = "dev"

var rootCmd = &cobra.Command{
	Use:     "tgbot",
	Short:   "A simple Telegram bot written in Go",
	Version: appVersion,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
