package unsafe

import (
	"encoding/binary"
	"testing"

	"github.com/yourpwnguy/strix/internal/elf/types"
)

func TestHasValidMagic(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want bool
	}{
		{"valid", []byte("\x7fELF"), true},
		{"trailing data", []byte("\x7fELFrest"), true},
		{"bad magic", []byte("\x00ELF"), false},
		{"short", []byte("\x7fEL"), false},
		{"nil", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasValidMagic(tt.data); got != tt.want {
				t.Fatalf("HasValidMagic(%q) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}

func TestHasMinimumSize(t *testing.T) {
	if !HasMinimumSize(make([]byte, 64)) {
		t.Fatal("HasMinimumSize(64 bytes) = false, want true")
	}
	if HasMinimumSize(make([]byte, 63)) {
		t.Fatal("HasMinimumSize(63 bytes) = true, want false")
	}
	if HasMinimumSize(nil) {
		t.Fatal("HasMinimumSize(nil) = true, want false")
	}
}

func TestCastHeader(t *testing.T) {
	data := make([]byte, 64)
	copy(data, "\x7fELF")

	hdr := CastHeader(data)
	want := [4]uint8{0x7f, 'E', 'L', 'F'}
	if hdr.E_ident.FileIdn != want {
		t.Fatalf("CastHeader() magic = %x, want %x", hdr.E_ident.FileIdn, want)
	}
}

func TestCastProgramHeaders(t *testing.T) {
	data := make([]byte, 64+2*56)
	binary.LittleEndian.PutUint32(data[64:], types.PT_LOAD)
	binary.LittleEndian.PutUint32(data[64+56:], types.PT_DYNAMIC)

	phdr := CastProgramHeaders(data, 2, 64)
	if len(phdr) != 2 {
		t.Fatalf("len(phdr) = %d, want 2", len(phdr))
	}
	if phdr[1].P_type != types.PT_DYNAMIC {
		t.Fatalf("P_type = %#x, want %#x", phdr[1].P_type, types.PT_DYNAMIC)
	}
}

func TestCastSectionHeaders(t *testing.T) {
	data := make([]byte, 64+2*64)
	binary.LittleEndian.PutUint32(data[64+4:], types.SHT_PROGBITS)
	binary.LittleEndian.PutUint32(data[64+64+4:], types.SHT_SYMTAB)

	shdr := CastSectionHeaders(data, 2, 64)
	if len(shdr) != 2 {
		t.Fatalf("len(shdr) = %d, want 2", len(shdr))
	}
	if shdr[1].Sh_type != types.SHT_SYMTAB {
		t.Fatalf("Sh_type = %#x, want %#x", shdr[1].Sh_type, types.SHT_SYMTAB)
	}
}
