package types

import (
	"strings"
	"testing"
)

func FuzzCstring(f *testing.F) {
	f.Add([]byte("\x00.text\x00"), uint32(1))
	f.Add([]byte{}, uint32(0))
	f.Add([]byte("data"), uint32(10))

	f.Fuzz(func(t *testing.T, table []byte, offset uint32) {
		got := Cstring(table, offset)
		if uint64(offset) >= uint64(len(table)) {
			if got != "" {
				t.Fatalf("Cstring(%q, %d) = %q, want empty", table, offset, got)
			}
			return
		}

		if got == "" {
			return
		}

		rest := table[offset:]
		if !strings.HasPrefix(string(rest), got) || len(got) >= len(rest) || rest[len(got)] != 0 {
			t.Fatalf("Cstring(%q, %d) = %q, which does not stop at a NUL in the table", table, offset, got)
		}
	})
}

func FuzzGetInterpreter(f *testing.F) {
	f.Add([]byte("/lib/ld.so\x00"), uint64(0), uint64(10), uint32(PT_INTERP))
	f.Add([]byte{}, uint64(0), uint64(0), uint32(PT_INTERP))
	f.Add([]byte("short"), uint64(10), uint64(4), uint32(PT_LOAD))

	f.Fuzz(func(t *testing.T, data []byte, off, size uint64, ptype uint32) {
		phdr := []Elf64_Phdr{{P_type: ptype, P_offset: off, P_filesz: size}}
		got := GetInterpreter(phdr, data)

		if ptype != PT_INTERP {
			if got != "<Interpreter not available>" {
				t.Fatalf("GetInterpreter() = %q for a non-interp segment", got)
			}
			return
		}
		if got == "<Empty interpreter>" || got == "<Invalid interpreter offset>" {
			return
		}
		if strings.ContainsRune(got, 0) || !strings.Contains(string(data), got) {
			t.Fatalf("GetInterpreter() = %q, not a NUL-free slice of %q", got, data)
		}
	})
}
