package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/yourpwnguy/strix/internal/ui"
)

// Version is the build version, set at link time with -ldflags.
var Version string = "dev"

var rootCmd = &cobra.Command{
	Use:          "strix",
	Short:        "A better and faster way to parse ELF files",
	Version:      Version,
	SilenceUsage: true,
}

// Execute runs the root command and exits with status 1 when a command fails.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.SetErrPrefix(ui.ErrorPrefix())
	rootCmd.AddCommand(ehdrCmd)
	rootCmd.AddCommand(phdrCmd)
	rootCmd.AddCommand(shdrCmd)
}
