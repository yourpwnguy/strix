package parser

import (
	"fmt"

	"github.com/yourpwnguy/strix/internal/elf/types"
	"github.com/yourpwnguy/strix/internal/unsafe"
)

// elf64EhdrSize is sizeof(Elf64_Ehdr) from the ELF64 ABI.
const elf64EhdrSize = 64

// ParseELFHeader validates and parses the ELF64 header from the provided byte slice.
// Returns an error if the magic number is invalid, the data is too small, the file
// is not a current-version 64-bit little-endian ELF, or the header size field does
// not match the ABI.
func ParseELFHeader(data []byte) (*types.Elf64_Ehdr, error) {
	if !unsafe.HasMinimumSize(data) {
		return nil, fmt.Errorf("file too small to be ELF: %d bytes", len(data))
	}

	if !unsafe.HasValidMagic(data[:4]) {
		return nil, fmt.Errorf("invalid ELF magic value: %#04x", data[:4])
	}

	// EI_CLASS, EI_DATA and EI_VERSION live at offsets 4, 5 and 6. We only
	// cast to Elf64_Ehdr and only decode little-endian fields, so reject the
	// rest here.
	if data[4] != types.ELFCLASS64 {
		return nil, fmt.Errorf("unsupported ELF class: %s", types.GetEiClass(data[4]))
	}

	if data[5] != types.ELFDATA2LSB {
		return nil, fmt.Errorf("unsupported data encoding: %s", types.GetEiData(data[5]))
	}

	if data[6] != types.EV_CURRENT {
		return nil, fmt.Errorf("unsupported ELF version: %d", data[6])
	}

	hdr := unsafe.CastHeader(data)
	if hdr.E_version != uint32(types.EV_CURRENT) {
		return nil, fmt.Errorf("unsupported object version: %#x", hdr.E_version)
	}

	if hdr.E_ehsize != elf64EhdrSize {
		return nil, fmt.Errorf("unexpected ELF header size: %d", hdr.E_ehsize)
	}

	return hdr, nil
}
