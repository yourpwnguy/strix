package parser

import (
	"fmt"

	"github.com/yourpwnguy/strix/internal/elf/types"
	"github.com/yourpwnguy/strix/internal/unsafe"
)

// ParseELFHeader validates and parses the ELF64 header from the provided byte slice.
// Returns an error if the magic number is invalid, the data is too small, or the
// file is not 64-bit little-endian.
func ParseELFHeader(data []byte) (*types.Elf64_Ehdr, error) {
	if !unsafe.HasMinimumSize(data) {
		return nil, fmt.Errorf("file too small to be ELF: %d bytes", len(data))
	}

	if !unsafe.HasValidMagic(data[:4]) {
		return nil, fmt.Errorf("invalid ELF magic value: %#04x", data[:4])
	}

	// EI_CLASS and EI_DATA live at offsets 4 and 5 in e_ident. We only cast to
	// Elf64_Ehdr and only decode little-endian fields, so reject the rest here.
	if data[4] != types.ELFCLASS64 {
		return nil, fmt.Errorf("unsupported ELF class: %s", types.GetEiClass(data[4]))
	}

	if data[5] != types.ELFDATA2LSB {
		return nil, fmt.Errorf("unsupported data encoding: %s", types.GetEiData(data[5]))
	}

	return unsafe.CastHeader(data), nil
}
