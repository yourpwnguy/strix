package parser

import (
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
