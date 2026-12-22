package cmd

import (
	"errors"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yourpwnguy/strix/internal/elf"
	"github.com/yourpwnguy/strix/internal/elf/format"
)

// shdrWide is set by the --wide flag to disable section name truncation.
var shdrWide bool

// shdrCmd displays ELF section headers with colored output.
var shdrCmd = &cobra.Command{
	Use:     "shdr <file>",
	Short:   "Display section headers from an ELF file",
	Long:    "Parse and display the section headers from a given ELF file in a structured and colorized format.",
	Example: "strix shdr /bin/ls",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if strings.TrimSpace(args[0]) == "" {
			return errors.New("provide an argument")
		}

		// Initialises a new parser
		elfParser, err := elf.Open(args[0])
		if err != nil {
			return err
		}
		defer elfParser.Close()

		// Parse the ELF header.
		ehdr, err := elfParser.ELFHeader()
		if err != nil {
			return err
		}

		// Parse the section headers.
		shdr, err := elfParser.SectionHeaders()
		if err != nil {
			return err
		}

		// Pretty print the section headers.
		format.PrintSectionHeaders(ehdr, shdr, elfParser.Data(), shdrWide)
		return nil
	},
}

func init() {
	shdrCmd.Flags().BoolVar(&shdrWide, "wide", false, "Show full section names without truncating")
}
