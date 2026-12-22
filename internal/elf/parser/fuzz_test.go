package parser

import (
	"encoding/binary"
	"testing"

	"github.com/yourpwnguy/strix/internal/elf/types"
)

func FuzzParseELFHeader(f *testing.F) {
	badVersion := validHeader()
	badVersion[6] = 0

	f.Add(validHeader())
	f.Add(validHeader()[:63])
	f.Add(badVersion)
	f.Add([]byte{})
	f.Add([]byte("\x7fELF\x01\x01\x01"))
	f.Add([]byte("\x7fELF\x02\x02\x01"))

	f.Fuzz(func(t *testing.T, data []byte) {
		hdr, err := ParseELFHeader(data)
		if err != nil {
			return
		}

		if hdr.E_ident.FileIdn != [4]uint8{0x7f, 'E', 'L', 'F'} {
			t.Fatalf("accepted bad magic: %x", hdr.E_ident.FileIdn)
		}
		if hdr.E_version != uint32(types.EV_CURRENT) {
			t.Fatalf("accepted object version %#x", hdr.E_version)
		}
		if hdr.E_ehsize != elf64EhdrSize {
			t.Fatalf("accepted header size %d", hdr.E_ehsize)
		}
	})
}

func FuzzParseHeaderChain(f *testing.F) {
	// Room for four program headers and four section headers so mutations
	// can reach the table parsers instead of stopping at the bounds checks.
	seed := make([]byte, 64+4*56+4*64)
	copy(seed, validHeader())
	binary.LittleEndian.PutUint64(seed[32:], 64)
	binary.LittleEndian.PutUint64(seed[40:], 64+4*56)
	binary.LittleEndian.PutUint16(seed[54:], 56)
	binary.LittleEndian.PutUint16(seed[56:], 4)
	binary.LittleEndian.PutUint16(seed[58:], 64)
	binary.LittleEndian.PutUint16(seed[60:], 4)

	f.Add(seed)
	f.Add(validHeader())
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		ehdr, err := ParseELFHeader(data)
		if err != nil {
			return
		}

		if phdr, err := ParseProgramHeaders(data, ehdr); err == nil && len(phdr) != int(ehdr.E_phnum) {
			t.Fatalf("got %d program headers, want %d", len(phdr), ehdr.E_phnum)
		}

		shdr, err := ParseSectionHeaders(data, ehdr)
		if err != nil {
			return
		}
		if len(shdr) != int(ehdr.E_shnum) {
			t.Fatalf("got %d section headers, want %d", len(shdr), ehdr.E_shnum)
		}
		if ehdr.E_shstrndx != types.SHN_UNDEF && shdr[ehdr.E_shstrndx].Sh_type != types.SHT_STRTAB {
			t.Fatalf("accepted name table with type %#x", shdr[ehdr.E_shstrndx].Sh_type)
		}
	})
}

func FuzzParseSectionHeaders(f *testing.F) {
	f.Add(uint16(1), uint16(64), uint64(64), uint16(0), make([]byte, 128))
	f.Add(uint16(0), uint16(0), uint64(0), uint16(0), []byte{})
	f.Add(uint16(1), uint16(64), uint64(64), uint16(1), make([]byte, 128))

	f.Fuzz(func(t *testing.T, shnum, shentsize uint16, shoff uint64, shstrndx uint16, data []byte) {
		ehdr := &types.Elf64_Ehdr{
			E_shnum:     shnum,
			E_shentsize: shentsize,
			E_shoff:     shoff,
			E_shstrndx:  shstrndx,
		}

		shdr, err := ParseSectionHeaders(data, ehdr)
		if err != nil {
			return
		}
		if shnum == 0 && shstrndx != types.SHN_UNDEF {
			t.Fatalf("accepted shstrndx %d with no sections", shstrndx)
		}
		if len(shdr) != int(shnum) {
			t.Fatalf("got %d section headers, want %d", len(shdr), shnum)
		}
		if shstrndx != types.SHN_UNDEF && shdr[shstrndx].Sh_type != types.SHT_STRTAB {
			t.Fatalf("accepted name table type %#x", shdr[shstrndx].Sh_type)
		}
	})
}

func FuzzParseProgramHeaders(f *testing.F) {
	f.Add(uint16(1), uint16(56), uint64(64), make([]byte, 120))
	f.Add(uint16(0), uint16(0), uint64(0), []byte{})
	f.Add(uint16(1), uint16(56), uint64(0), make([]byte, 120))

	f.Fuzz(func(t *testing.T, phnum, phentsize uint16, phoff uint64, data []byte) {
		ehdr := &types.Elf64_Ehdr{
			E_phnum:     phnum,
			E_phentsize: phentsize,
			E_phoff:     phoff,
		}

		phdr, err := ParseProgramHeaders(data, ehdr)
		if err != nil {
			return
		}
		if len(phdr) != int(phnum) {
			t.Fatalf("got %d program headers, want %d", len(phdr), phnum)
		}
		if phnum > 0 && phoff < uint64(elf64EhdrSize) {
			t.Fatalf("accepted program header table at %#x", phoff)
		}
	})
}
