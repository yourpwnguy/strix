package format

import (
	"strings"
	"testing"

	"github.com/fatih/color"
	"github.com/yourpwnguy/strix/internal/elf/types"
)

func disableColor(t *testing.T) {
	t.Helper()
	old := color.NoColor
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = old })
}

func TestFormatELFHeader(t *testing.T) {
	disableColor(t)

	ehdr := &types.Elf64_Ehdr{
		E_type:      types.ET_DYN,
		E_machine:   types.EM_X86_64,
		E_version:   uint32(types.EV_CURRENT),
		E_entry:     0x1234,
		E_phoff:     64,
		E_shoff:     0x200,
		E_ehsize:    64,
		E_phentsize: 56,
		E_phnum:     1,
		E_shentsize: 64,
		E_shnum:     2,
		E_shstrndx:  1,
	}
	copy(ehdr.E_ident.FileIdn[:], "\x7fELF")
	ehdr.E_ident.Ei_class = types.ELFCLASS64
	ehdr.E_ident.Ei_data = types.ELFDATA2LSB
	ehdr.E_ident.Ei_version = types.EV_CURRENT

	phdr := []types.Elf64_Phdr{{P_type: types.PT_INTERP}}
	out := formatELFHeader(ehdr, phdr)

	for _, want := range []string{
		"ELF Header:",
		"ELF64",
		"2's complement, little endian",
		"1 (current)",
		"DYN (Position-Independent Executable file)",
		"Advanced Micro Devices X86-64",
		"Entry Point Address:",
		"0x0000000000001234",
		"Number of program headers:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("formatELFHeader() missing %q\noutput:\n%s", want, out)
		}
	}
}
