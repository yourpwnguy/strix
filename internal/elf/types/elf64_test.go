package types

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

// The parser casts raw file bytes directly onto these structs, so a layout
// change silently shifts every field after it. Pin the sizes and offsets that
// the ELF64 ABI guarantees.
func TestElf64StructLayout(t *testing.T) {
	sizes := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Elf64_Ehdr", unsafe.Sizeof(Elf64_Ehdr{}), 64},
		{"Elf64_Phdr", unsafe.Sizeof(Elf64_Phdr{}), 56},
		{"Elf64_Shdr", unsafe.Sizeof(Elf64_Shdr{}), 64},
	}
	for _, s := range sizes {
		if s.got != s.want {
			t.Errorf("sizeof(%s) = %d, want %d", s.name, s.got, s.want)
		}
	}

	sh := Elf64_Shdr{}
	offsets := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Sh_name", unsafe.Offsetof(sh.Sh_name), 0},
		{"Sh_type", unsafe.Offsetof(sh.Sh_type), 4},
		{"Sh_flags", unsafe.Offsetof(sh.Sh_flags), 8},
		{"Sh_addr", unsafe.Offsetof(sh.Sh_addr), 16},
		{"Sh_offset", unsafe.Offsetof(sh.Sh_offset), 24},
		{"Sh_size", unsafe.Offsetof(sh.Sh_size), 32},
		{"Sh_link", unsafe.Offsetof(sh.Sh_link), 40},
		{"Sh_info", unsafe.Offsetof(sh.Sh_info), 44},
		{"Sh_addralign", unsafe.Offsetof(sh.Sh_addralign), 48},
		{"Sh_entsize", unsafe.Offsetof(sh.Sh_entsize), 56},
	}
	for _, o := range offsets {
		if o.got != o.want {
			t.Errorf("offsetof(Elf64_Shdr.%s) = %d, want %d", o.name, o.got, o.want)
		}
	}
}

// sh_flags is an Elf64_Xword in the ABI. Bits above 31 are reserved today,
// but they still have to survive the zero-copy cast instead of being cut off.
func TestSectionFlagsKeepHighBits(t *testing.T) {
	raw := make([]byte, 64)
	const highBit = uint64(1) << 40
	binary.LittleEndian.PutUint64(raw[8:16], highBit)

	sh := (*Elf64_Shdr)(unsafe.Pointer(&raw[0]))
	if sh.Sh_flags != highBit {
		t.Fatalf("Sh_flags = %#x, want %#x", sh.Sh_flags, highBit)
	}
}
