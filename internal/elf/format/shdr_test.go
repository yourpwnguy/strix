package format

import (
	"strings"
	"testing"

	"github.com/yourpwnguy/strix/internal/elf/types"
)

func TestFormatSectionHeaders(t *testing.T) {
	disableColor(t)

	t.Run("no sections", func(t *testing.T) {
		out := formatSectionHeaders(&types.Elf64_Ehdr{}, nil, nil, false)
		if !strings.Contains(out, "There are no section headers in this file.") {
			t.Fatalf("formatSectionHeaders() missing no-sections notice:\n%s", out)
		}
		if strings.Contains(out, "Name") {
			t.Fatalf("formatSectionHeaders() printed the column headings with no rows:\n%s", out)
		}
	})

	t.Run("with sections", func(t *testing.T) {
		names := []byte("\x00.text\x00")
		ehdr := &types.Elf64_Ehdr{E_shnum: 3, E_shoff: 0x200, E_shstrndx: 1}
		shdr := []types.Elf64_Shdr{
			{},
			{Sh_type: types.SHT_STRTAB, Sh_size: uint64(len(names))},
			{
				Sh_name:      1,
				Sh_type:      types.SHT_PROGBITS,
				Sh_flags:     types.SHF_ALLOC | types.SHF_EXECINSTR,
				Sh_addr:      0x1000,
				Sh_offset:    0x10,
				Sh_size:      0x20,
				Sh_link:      5,
				Sh_info:      1,
				Sh_entsize:   0x18,
				Sh_addralign: 4,
			},
		}

		out := formatSectionHeaders(ehdr, shdr, names, false)
		for _, want := range []string{
			"Section Headers: 3 entries (offset 0x200)",
			"EntSize",
			"Link",
			"Info",
			".text",
			"PROGBITS",
			"0x0000000000001000",
			"0x00000010",
			"0x00000020",
			"0x0018",
			"AX",
			"0x0004",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("formatSectionHeaders() missing %q\noutput:\n%s", want, out)
			}
		}

		var textLine string
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, ".text") {
				textLine = line
				break
			}
		}
		if !strings.HasSuffix(textLine, "5     1") {
			t.Errorf("formatSectionHeaders() .text row = %q, want link 5 and info 1", textLine)
		}
	})

	t.Run("long name", func(t *testing.T) {
		const full = ".this_is_a_very_long_section_name"
		names := []byte("\x00" + full + "\x00")
		ehdr := &types.Elf64_Ehdr{E_shnum: 3, E_shstrndx: 1}
		shdr := []types.Elf64_Shdr{
			{},
			{Sh_type: types.SHT_STRTAB, Sh_size: uint64(len(names))},
			{Sh_name: 1, Sh_type: types.SHT_PROGBITS},
		}

		out := formatSectionHeaders(ehdr, shdr, names, false)
		if want := full[:20] + "..."; !strings.Contains(out, want) {
			t.Errorf("formatSectionHeaders() missing truncated name %q\noutput:\n%s", want, out)
		}
		if strings.Contains(out, full) {
			t.Errorf("formatSectionHeaders() printed the untruncated name\noutput:\n%s", out)
		}

		wide := formatSectionHeaders(ehdr, shdr, names, true)
		if !strings.Contains(wide, full+" PROGBITS") {
			t.Errorf("formatSectionHeaders(..., true) missing full name and separator %q\noutput:\n%s", full+" PROGBITS", wide)
		}
	})
}
