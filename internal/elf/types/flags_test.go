package types

import "testing"

func TestGetShFlagsString(t *testing.T) {
	tests := []struct {
		name  string
		flags uint64
		want  string
	}{
		{"write alloc", SHF_WRITE | SHF_ALLOC, "WA"},
		{"exec alloc", SHF_EXECINSTR | SHF_ALLOC, "AX"},
		{"merge strings", SHF_MERGE | SHF_STRINGS, "MS"},
		{"retain", SHF_GNU_RETAIN, "R"},
		{"os specific", 1 << 20, "o"},
		{"processor specific", 0x10000000, "p"},
		{"exclude", SHF_EXCLUDE, "E"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetShFlagsString(tt.flags); got != tt.want {
				t.Fatalf("GetShFlagsString(%#x) = %q, want %q", tt.flags, got, tt.want)
			}
		})
	}
}
