package parser

import (
	"strings"
	"testing"

	"github.com/yourpwnguy/strix/internal/elf/types"
)

func TestParseSectionHeaders(t *testing.T) {
	data := make([]byte, 64)

	t.Run("valid", func(t *testing.T) {
		ehdr := &types.Elf64_Ehdr{E_shnum: 1, E_shentsize: 64, E_shoff: 0, E_shstrndx: 0}
		shdr, err := ParseSectionHeaders(data, ehdr)
		if err != nil {
			t.Fatalf("ParseSectionHeaders() error = %v", err)
		}
		if len(shdr) != 1 {
			t.Fatalf("len(shdr) = %d, want 1", len(shdr))
		}
	})

	t.Run("name table index out of range", func(t *testing.T) {
		ehdr := &types.Elf64_Ehdr{E_shnum: 1, E_shentsize: 64, E_shoff: 0, E_shstrndx: 1}
		_, err := ParseSectionHeaders(data, ehdr)
		if err == nil || !strings.Contains(err.Error(), "name table index") {
			t.Fatalf("ParseSectionHeaders() error = %v, want an index error", err)
		}
	})
}
