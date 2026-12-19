package format

import (
	"fmt"
	"strings"

	"github.com/yourpwnguy/strix/internal/elf/types"
	"github.com/yourpwnguy/strix/internal/ui"
)

// PrintELFHeader displays the ELF header in a colored, formatted layout.
func PrintELFHeader(ehdr *types.Elf64_Ehdr, phdr []types.Elf64_Phdr) {
	fmt.Print(formatELFHeader(ehdr, phdr))
}

// formatELFHeader builds the ELF header output.
func formatELFHeader(ehdr *types.Elf64_Ehdr, phdr []types.Elf64_Phdr) string {
	e_ident := &ehdr.E_ident

	var sb strings.Builder
	sb.Grow(2048)

	// Header
	sb.WriteString(ui.Bold.Sprint("ELF Header:\n"))

	// e_ident magic bytes
	sb.WriteString(ui.Cyan.Sprint("  Magic:   "))
	sb.WriteString(ui.Magenta.Sprintf("%02x %02x %02x %02x ",
		e_ident.FileIdn[0],
		e_ident.FileIdn[1],
		e_ident.FileIdn[2],
		e_ident.FileIdn[3],
	))

	// e_ident (rest of the bytes)
	fmt.Fprintf(&sb, "%02x %02x %02x %02x %02x ",
		e_ident.Ei_class,
		e_ident.Ei_data,
		e_ident.Ei_version,
		e_ident.Ei_osabi,
		e_ident.Ei_abiversion,
	)

	// e_ident - ei_pad bytes
	for _, b := range e_ident.Ei_pad {
		fmt.Fprintf(&sb, "%02x ", b)
	}
	sb.WriteByte('\n')

	// ELF Class Information
	writeLabeled(&sb, "Class:", ui.Green.Sprint(types.GetEiClass(e_ident.Ei_class)))

	// ELF Data
	writeLabeled(&sb, "Data:", ui.Green.Sprint(types.GetEiData(e_ident.Ei_data)))

	// ELF Version
	writeLabeled(&sb, "Version:", ui.Green.Sprintf("%d (current)", e_ident.Ei_version))

	// ELF OS/ABI
	writeLabeled(&sb, "OS/ABI:", ui.Green.Sprint(types.GetEiOSABI(e_ident.Ei_osabi)))

	// ELF ABI Version
	writeLabeled(&sb, "ABI Version:", ui.Green.Sprintf("%d", e_ident.Ei_abiversion))

	// ELF Object file type
	writeLabeled(&sb, "Type:", ui.Yellow.Sprint(types.GetEType(ehdr.E_type, types.HasInterpreter(phdr))))

	// ELF Machine - Architecture Information
	eMachine := types.GetEMachine(ehdr.E_machine)
	machine := ui.Green.Sprint(eMachine)
	if strings.Contains(eMachine, "Advanced Micro Devices") {
		machine = ui.Red.Sprint(eMachine)
	}
	writeLabeled(&sb, "Machine:", machine)

	// ELF Object file version
	writeLabeled(&sb, "Version:", ui.Green.Sprintf("%#x", ehdr.E_version))

	// ELF Entry point virtual address
	writeLabeled(&sb, "Entry Point Address:", ui.Yellow.Sprintf("%#016x", ehdr.E_entry))

	// ELF Program header table file offset
	writeLabeled(&sb, "Start of program headers:", ui.Green.Sprintf("%d (bytes into file)", ehdr.E_phoff))

	// ELF Section header table file offset
	writeLabeled(&sb, "Start of section headers:", ui.Green.Sprintf("%d (bytes into file)", ehdr.E_shoff))

	// ELF Processor-specific flags
	writeLabeled(&sb, "Flags:", ui.Green.Sprintf("%#x", ehdr.E_flags))

	// ELF Header size in bytes
	writeLabeled(&sb, "Size of this header:", ui.Blue.Sprintf("%d (bytes)", ehdr.E_ehsize))

	// ELF Program header table entry size
	writeLabeled(&sb, "Size of program headers:", ui.Blue.Sprintf("%d (bytes)", ehdr.E_phentsize))

	// ELF Program header table entry count
	writeLabeled(&sb, "Number of program headers:", ui.Green.Sprintf("%d", ehdr.E_phnum))

	// ELF Section header table entry size
	writeLabeled(&sb, "Size of section headers:", ui.Blue.Sprintf("%d (bytes)", ehdr.E_shentsize))

	// ELF Section header table entry count
	writeLabeled(&sb, "Number of section headers:", ui.Green.Sprintf("%d", ehdr.E_shnum))

	// ELF Section header string table index
	writeLabeled(&sb, "Section header string table index:", ui.Green.Sprintf("%d", ehdr.E_shstrndx))

	// ELF Single output
	return sb.String()
}

// writeLabeled writes a label in the fixed-width left column followed by its
// already-styled value and a newline.
func writeLabeled(sb *strings.Builder, label, value string) {
	sb.WriteString(ui.Cyan.Sprintf("  %-35s", label))
	sb.WriteString(value)
	sb.WriteByte('\n')
}
