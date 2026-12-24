package cmd

import (
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/yourpwnguy/strix/internal/ui"
)

// Version is the build version, set at link time with -ldflags.
var Version string = "dev"

// noColor is set by the --no-color persistent flag.
var noColor bool

var rootCmd = &cobra.Command{
	Use:          "strix",
	Short:        "A better and faster way to parse ELF files",
	Version:      Version,
	SilenceUsage: true,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if noColor {
			color.NoColor = true
		}
		cmd.Root().SetErrPrefix(ui.ErrorPrefix())
	},
}

// Execute runs the root command and exits with status 1 when a command fails.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.SetErrPrefix(ui.ErrorPrefix())
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable colored output")
	rootCmd.AddCommand(ehdrCmd)
	rootCmd.AddCommand(phdrCmd)
	rootCmd.AddCommand(shdrCmd)
	rootCmd.AddCommand(strtabCmd)
}
