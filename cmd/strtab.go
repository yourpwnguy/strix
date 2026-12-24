package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yourpwnguy/strix/internal/elf"
	"github.com/yourpwnguy/strix/internal/elf/format"
	"github.com/yourpwnguy/strix/internal/elf/types"
)

// strtabCmd dumps the strings stored in a string table section.
var strtabCmd = &cobra.Command{
	Use:     "strtab <file> [section]",
	Short:   "Dump the strings from a string table section",
	Long:    "Dump every string from a string table section like .strtab or .dynstr, printing the offset of each string inside the section.",
	Example: "strix strtab /bin/ls .dynstr",
	Args:    cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if strings.TrimSpace(args[0]) == "" {
			return errors.New("provide an argument")
		}

		// The symbol name table is what people usually want to look at.
		name := ".strtab"
		if len(args) == 2 {
			name = args[1]
		}

		// Initialises a new parser
		elfParser, err := elf.Open(args[0])
		if err != nil {
			return err
		}
		defer elfParser.Close()

		ehdr, err := elfParser.ELFHeader()
		if err != nil {
			return err
		}

		shdr, err := elfParser.SectionHeaders()
		if err != nil {
			return err
		}

		// Find the requested section by its name.
		strtab := types.GetStringTable(elfParser.Data(), ehdr, shdr)
		for i := range shdr {
			if types.GetSectionNameFromStringTable(strtab, &shdr[i]) != name {
				continue
			}

			if shdr[i].Sh_type != types.SHT_STRTAB {
				return fmt.Errorf("%s is not a string table", name)
			}

			data := types.SectionData(elfParser.Data(), &shdr[i])
			if data == nil {
				return fmt.Errorf("%s has invalid section data", name)
			}

			format.PrintStringTable(name, data)
			return nil
		}

		return fmt.Errorf("no section named %s", name)
	},
}
