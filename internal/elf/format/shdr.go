package format

import (
	"fmt"
	"strings"

	"github.com/yourpwnguy/strix/internal/elf/types"
	"github.com/yourpwnguy/strix/internal/ui"
)

// PrintSectionHeaders displays the section header table, resolving each name
// through the section string table. When wide is true, long names are not
// truncated.
func PrintSectionHeaders(ehdr *types.Elf64_Ehdr, shdr []types.Elf64_Shdr, data []byte, wide bool) {
	fmt.Print(formatSectionHeaders(ehdr, shdr, data, wide))
}

// formatSectionHeaders builds the section header output.
func formatSectionHeaders(ehdr *types.Elf64_Ehdr, shdr []types.Elf64_Shdr, data []byte, wide bool) string {
	var sb strings.Builder

	// Taking estimation
	sb.Grow(2048 + int(ehdr.E_shnum)*200)

	// Section headers count and offset
	sb.WriteString(ui.Cyan.Sprint("\nSection Headers: "))
	sb.WriteString(ui.Green.Sprintf("%d entries ", ehdr.E_shnum))
	sb.WriteString("(")
	sb.WriteString(ui.Yellow.Sprintf("offset %#x", ehdr.E_shoff))
	sb.WriteString(")\n\n")

	// Nothing else to show when the file has no section headers.
	if len(shdr) == 0 {
		sb.WriteString(ui.Yellow.Sprint("There are no section headers in this file.\n"))
		return sb.String()
	}

	sb.WriteString(
		ui.Magenta.Sprintf("%-7s%-24s%-16s%-19s%-11s%-11s%-8s%-8s%-8s%-6s%s\n",
			"",
			"Name",
			"Type",
			"Address",
			"Offset",
			"Size",
			"EntSize",
			"Flags",
			"Align",
			"Link",
			"Info",
		))

	strtab := types.GetStringTable(data, ehdr, shdr)

	// Table rows
	for i := range shdr {
		sh := &shdr[i]

		// Keep long names from pushing the rest of the row out of line.
		name := types.GetSectionNameFromStringTable(strtab, sh)
		if !wide {
			if len(name) > 23 {
				name = name[:20] + "..."
			}
		} else if len(name) >= 24 {
			name += " "
		}

		fmt.Fprintf(&sb, "%s%s%s%s%s%s%s%s%s%s%s\n",
			ui.Red.Sprintf("%-7s", fmt.Sprintf("[%02d]", i)),
			ui.Cyan.Sprintf("%-24s", name),
			ui.Yellow.Sprintf("%-16s", types.GetSType(sh.Sh_type)),
			ui.Green.Sprintf("%-19s", fmt.Sprintf("%#016x", sh.Sh_addr)),
			ui.Green.Sprintf("%-11s", fmt.Sprintf("%#08x", sh.Sh_offset)),
			ui.Green.Sprintf("%-11s", fmt.Sprintf("%#08x", sh.Sh_size)),
			ui.Yellow.Sprintf("%-8s", fmt.Sprintf("%#04x", sh.Sh_entsize)),
			ui.Yellow.Sprintf("%-8s", types.GetShFlagsString(sh.Sh_flags)),
			ui.Yellow.Sprintf("%-8s", fmt.Sprintf("%#04x", sh.Sh_addralign)),
			ui.Yellow.Sprintf("%-6d", sh.Sh_link),
			ui.Yellow.Sprintf("%d", sh.Sh_info),
		)
	}
	return sb.String()
}
