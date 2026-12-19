package parser

import (
	"fmt"

	"github.com/yourpwnguy/strix/internal/elf/types"
	"github.com/yourpwnguy/strix/internal/unsafe"
)

// elf64ShdrSize is sizeof(Elf64_Shdr) from the ELF64 ABI.
const elf64ShdrSize = 64

// ParseSectionHeaders validates and parses the ELF64 section headers.
func ParseSectionHeaders(data []byte, ehdr *types.Elf64_Ehdr) ([]types.Elf64_Shdr, error) {
	if ehdr.E_shnum == 0 {
		if ehdr.E_shstrndx != types.SHN_UNDEF {
			return nil, fmt.Errorf("section name table index %d without section headers", ehdr.E_shstrndx)
		}
		return nil, nil
	}

	if ehdr.E_shentsize != elf64ShdrSize {
		return nil, fmt.Errorf("unexpected section header entry size: %d (want %d)", ehdr.E_shentsize, elf64ShdrSize)
	}

	if ehdr.E_shoff < elf64EhdrSize {
		return nil, fmt.Errorf("section header table overlaps the ELF header: offset %#x", ehdr.E_shoff)
	}

	if !tableFits(data, ehdr.E_shoff, ehdr.E_shnum, ehdr.E_shentsize) {
		return nil, fmt.Errorf("section header table out of bounds: offset %#x, %d entries",
			ehdr.E_shoff,
			ehdr.E_shnum,
		)
	}

	// E_shstrndx may be SHN_UNDEF when the file has no section names.
	if ehdr.E_shstrndx == types.SHN_XINDEX {
		return nil, fmt.Errorf("extended section name table index is not supported")
	}

	if ehdr.E_shstrndx != types.SHN_UNDEF && ehdr.E_shstrndx >= ehdr.E_shnum {
		return nil, fmt.Errorf("section name table index out of range: %d", ehdr.E_shstrndx)
	}

	shdr := unsafe.CastSectionHeaders(data, ehdr.E_shnum, ehdr.E_shoff)

	// The name table index may be SHN_UNDEF when the file has no section names.
	if ehdr.E_shstrndx != types.SHN_UNDEF && shdr[ehdr.E_shstrndx].Sh_type != types.SHT_STRTAB {
		return nil, fmt.Errorf("section name table is not a string table: type %#x", shdr[ehdr.E_shstrndx].Sh_type)
	}

	return shdr, nil
}
