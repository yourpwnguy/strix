package format

import (
	"fmt"
	"strings"

	"github.com/yourpwnguy/strix/internal/elf/types"
	"github.com/yourpwnguy/strix/internal/ui"
)

// PrintProgramHeaders displays the program header table in a formatted layout.
func PrintProgramHeaders(ehdr *types.Elf64_Ehdr, phdr []types.Elf64_Phdr, shdr []types.Elf64_Shdr, data []byte) {
	fmt.Print(formatProgramHeaders(ehdr, phdr, shdr, data))
}

// formatProgramHeaders builds the program header output.
func formatProgramHeaders(ehdr *types.Elf64_Ehdr, phdr []types.Elf64_Phdr, shdr []types.Elf64_Shdr, data []byte) string {
	var sb strings.Builder

	// Basic estimation
	sb.Grow(2048 + int(ehdr.E_phnum)*200)

	// ELF Object Type
	sb.WriteString(ui.Cyan.Sprint("\nELF Type: "))
	sb.WriteString(ui.Green.Sprint(types.GetEType(ehdr.E_type, types.HasInterpreter(phdr))))
	sb.WriteByte('\n')

	// ELF Entry point virtual address
	sb.WriteString(ui.Cyan.Sprint("Entry: "))
	sb.WriteString(ui.Green.Sprintf("%#016x\n", ehdr.E_entry))

	// ELF Interpreter. Files without a PT_INTERP segment have no path to show.
	if types.HasInterpreter(phdr) {
		sb.WriteString(ui.Cyan.Sprint("Interpreter: "))
		sb.WriteString(ui.Green.Sprint(types.GetInterpreter(phdr, data)))
		sb.WriteByte('\n')
	}
	sb.WriteByte('\n')

	// Nothing else to show when the file has no program headers.
	if len(phdr) == 0 {
		sb.WriteString(ui.Yellow.Sprint("There are no program headers in this file.\n"))
		return sb.String()
	}

	// ELF Program headers count and offset
	sb.WriteString(ui.Cyan.Sprint("Program Headers: "))
	sb.WriteString(ui.Green.Sprintf("%d entries ", ehdr.E_phnum))
	sb.WriteString("(")
	sb.WriteString(ui.Yellow.Sprintf("offset %#x", ehdr.E_phoff))
	sb.WriteString(")\n\n")

	sb.WriteString(
		ui.Magenta.Sprintf("%-7s%-16s%-19s%-19s%s\n",
			"",
			"Type",
			"Offset",
			"VirtAddr",
			"PhysAddr",
		))
	sb.WriteString(
		ui.Magenta.Sprintf("%-7s%-16s%-19s%-19s%-6s%s\n",
			"",
			"",
			"FileSiz",
			"MemSiz",
			"Flags",
			"Align",
		))

	// Table rows
	for i := range phdr {
		ph := &phdr[i]
		fmt.Fprintf(&sb, "%s%s%s%s%s\n",
			ui.Red.Sprintf("%-7s", fmt.Sprintf("[%02d]", i)),
			ui.Cyan.Sprintf("%-16s", types.GetPType(ph.P_type)),
			ui.Green.Sprintf("%-19s", fmt.Sprintf("%#016x", ph.P_offset)),
			ui.Green.Sprintf("%-19s", fmt.Sprintf("%#016x", ph.P_vaddr)),
			ui.Green.Sprintf("%#016x", ph.P_paddr),
		)
		fmt.Fprintf(&sb, "%-7s%-16s%s%s%s%s\n",
			"",
			"",
			ui.Green.Sprintf("%-19s", fmt.Sprintf("%#016x", ph.P_filesz)),
			ui.Green.Sprintf("%-19s", fmt.Sprintf("%#016x", ph.P_memsz)),
			types.GetPFlags(ph.P_flags),
			ui.Yellow.Sprintf("%#04x", ph.P_align),
		)
	}

	printSectionMapping(
		&sb,
		ehdr,
		phdr,
		shdr,
		data,
	)

	return sb.String()
}

// printSectionMapping prints which sections belong to each program segment.
// This shows how the linker packed sections into loadable segments.
func printSectionMapping(sb *strings.Builder, ehdr *types.Elf64_Ehdr, phdr []types.Elf64_Phdr, shdr []types.Elf64_Shdr, data []byte) {
	// Without a usable section name table there is nothing to map.
	strs := types.GetStringTable(data, ehdr, shdr)
	if len(strs) == 0 {
		return
	}

	sb.WriteString(ui.Cyan.Sprint("\nSection to Segment mapping:\n"))
	sb.WriteString(ui.Magenta.Sprint(" Segment", " Sections...\n"))

	for i, ph := range phdr {
		sb.WriteString(ui.Yellow.Sprintf("  %02d     ", i))

		for _, sh := range shdr {
			if sh.Sh_type == types.SHT_NULL {
				continue
			}

			if types.SectionInSegment(sh, ph) {
				sb.WriteString(ui.Green.Sprint(types.Cstring(strs, sh.Sh_name)) + " ")
			}
		}
		sb.WriteByte('\n')
	}
}
