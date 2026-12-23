package format

import (
	"strings"
	"testing"

	"github.com/yourpwnguy/strix/internal/elf/types"
)

func TestFormatProgramHeaders(t *testing.T) {
	disableColor(t)

	t.Run("no headers", func(t *testing.T) {
		out := formatProgramHeaders(&types.Elf64_Ehdr{E_type: types.ET_REL}, nil, nil, nil)
		if !strings.Contains(out, "There are no program headers in this file.") {
			t.Fatalf("formatProgramHeaders() missing no-headers notice:\n%s", out)
		}
		if strings.Contains(out, "Program Headers: ") {
			t.Fatalf("formatProgramHeaders() printed the table heading with no rows:\n%s", out)
		}
	})

	t.Run("without section names", func(t *testing.T) {
		ehdr := &types.Elf64_Ehdr{E_type: types.ET_DYN, E_phoff: 64, E_phnum: 1}
		phdr := []types.Elf64_Phdr{{P_type: types.PT_LOAD, P_offset: 0, P_filesz: 0x10}}
		shdr := []types.Elf64_Shdr{{}}

		out := formatProgramHeaders(ehdr, phdr, shdr, nil)
		if !strings.Contains(out, "Program Headers: 1 entries") {
			t.Fatalf("formatProgramHeaders() missing program header table:\n%s", out)
		}
		if strings.Contains(out, "Section to Segment mapping:") {
			t.Fatalf("formatProgramHeaders() printed a mapping without a name table:\n%s", out)
		}
	})

	t.Run("with headers", func(t *testing.T) {
		interp := []byte("/lib/ld.so\x00")
		names := []byte("\x00.text\x00")
		data := append(append([]byte{}, interp...), names...)

		ehdr := &types.Elf64_Ehdr{
			E_type:     types.ET_DYN,
			E_entry:    0x1000,
			E_phoff:    64,
			E_phnum:    2,
			E_shnum:    3,
			E_shstrndx: 1,
		}
		phdr := []types.Elf64_Phdr{
			{P_type: types.PT_INTERP, P_offset: 0, P_filesz: uint64(len(interp))},
			{P_type: types.PT_LOAD, P_flags: types.PF_R | types.PF_X, P_offset: 0, P_filesz: 0x20, P_memsz: 0x20},
		}
		shdr := []types.Elf64_Shdr{
			{},
			{Sh_type: types.SHT_STRTAB, Sh_offset: uint64(len(interp)), Sh_size: uint64(len(names))},
			{Sh_name: 1, Sh_type: types.SHT_PROGBITS, Sh_flags: types.SHF_ALLOC | types.SHF_EXECINSTR, Sh_size: 0x10},
		}

		out := formatProgramHeaders(ehdr, phdr, shdr, data)
		for _, want := range []string{
			"DYN (Position-Independent Executable file)",
			"Entry: 0x0000000000001000",
			"Interpreter: /lib/ld.so",
			"Program Headers: 2 entries (offset 0x40)",
			"INTERP",
			"LOAD",
			"R   E 0x0000",
			"Section to Segment mapping:",
			".text",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("formatProgramHeaders() missing %q\noutput:\n%s", want, out)
			}
		}
	})
}
