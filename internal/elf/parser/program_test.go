package parser

import (
	"strings"
	"testing"

	"github.com/yourpwnguy/strix/internal/elf/types"
)

func TestParseProgramHeaders(t *testing.T) {
	data := make([]byte, 120)

	t.Run("valid", func(t *testing.T) {
		ehdr := &types.Elf64_Ehdr{E_phnum: 1, E_phentsize: 56, E_phoff: 64}
		phdr, err := ParseProgramHeaders(data, ehdr)
		if err != nil {
			t.Fatalf("ParseProgramHeaders() error = %v", err)
		}
		if len(phdr) != 1 {
			t.Fatalf("len(phdr) = %d, want 1", len(phdr))
		}
	})

	t.Run("no headers", func(t *testing.T) {
		ehdr := &types.Elf64_Ehdr{E_phnum: 0}
		phdr, err := ParseProgramHeaders(data, ehdr)
		if err != nil || phdr != nil {
			t.Fatalf("ParseProgramHeaders() = %v, %v, want nil, nil", phdr, err)
		}
	})

	t.Run("bad entry size", func(t *testing.T) {
		ehdr := &types.Elf64_Ehdr{E_phnum: 1, E_phentsize: 0, E_phoff: 64}
		_, err := ParseProgramHeaders(data, ehdr)
		if err == nil || !strings.Contains(err.Error(), "entry size") {
			t.Fatalf("ParseProgramHeaders() error = %v, want an entry size error", err)
		}
	})

	t.Run("table overlaps the header", func(t *testing.T) {
		ehdr := &types.Elf64_Ehdr{E_phnum: 1, E_phentsize: 56, E_phoff: 0}
		_, err := ParseProgramHeaders(data, ehdr)
		if err == nil || !strings.Contains(err.Error(), "overlaps") {
			t.Fatalf("ParseProgramHeaders() error = %v, want an overlap error", err)
		}
	})

	t.Run("table out of bounds", func(t *testing.T) {
		ehdr := &types.Elf64_Ehdr{E_phnum: 1, E_phentsize: 56, E_phoff: 100}
		_, err := ParseProgramHeaders(data, ehdr)
		if err == nil || !strings.Contains(err.Error(), "out of bounds") {
			t.Fatalf("ParseProgramHeaders() error = %v, want an out of bounds error", err)
		}
	})
}
