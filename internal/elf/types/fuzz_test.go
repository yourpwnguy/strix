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
