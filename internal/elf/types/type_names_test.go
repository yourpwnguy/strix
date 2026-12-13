package types

import "testing"

func TestGetPType(t *testing.T) {
	tests := []struct {
		name string
		in   uint32
		want string
	}{
		{"null", PT_NULL, "NULL"},
		{"load", PT_LOAD, "LOAD"},
		{"dynamic", PT_DYNAMIC, "DYNAMIC"},
		{"interp", PT_INTERP, "INTERP"},
		{"note", PT_NOTE, "NOTE"},
		{"phdr", PT_PHDR, "PHDR"},
		{"tls", PT_TLS, "TLS"},
		{"gnu eh frame", PT_GNU_EH_FRAME, "GNU_EH_FRAME"},
		{"gnu stack", PT_GNU_STACK, "GNU_STACK"},
		{"gnu relro", PT_GNU_RELRO, "GNU_RELRO"},
		{"gnu property", PT_GNU_PROPERTY, "GNU_PROPERTY"},
		{"gnu sframe", PT_GNU_SFRAME, "GNU_SFRAME"},
		{"sun wbss", PT_SUNWBSS, "SUNWBSS"},
		{"os specific", PT_LOOS, "OS_SPECIFIC: 0x60000000"},
		{"processor specific", PT_LOPROC, "PROC_SPECIFIC: 0x70000000"},
		{"unknown", 0x1234, "<Unknown: 0x1234>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetPType(tt.in); got != tt.want {
				t.Fatalf("GetPType(%#x) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestGetSType(t *testing.T) {
	tests := []struct {
		name string
		in   uint32
		want string
	}{
		{"null", SHT_NULL, "NULL"},
		{"progbits", SHT_PROGBITS, "PROGBITS"},
		{"symtab", SHT_SYMTAB, "SYMTAB"},
		{"strtab", SHT_STRTAB, "STRTAB"},
		{"rela", SHT_RELA, "RELA"},
		{"dynamic", SHT_DYNAMIC, "DYNAMIC"},
		{"note", SHT_NOTE, "NOTE"},
		{"nobits", SHT_NOBITS, "NOBITS"},
		{"dynsym", SHT_DYNSYM, "DYNSYM"},
		{"init array", SHT_INIT_ARRAY, "INIT_ARRAY"},
		{"group", SHT_GROUP, "GROUP"},
		{"relr", SHT_RELR, "RELR"},
		{"gnu sframe", SHT_GNU_SFRAME, "GNU_SFRAME"},
		{"gnu hash", SHT_GNU_HASH, "GNU_HASH"},
		{"gnu versym", SHT_GNU_versym, "GNU_versym"},
		{"os specific", SHT_LOOS, "OS_SPECIFIC"},
		{"processor specific", SHT_LOPROC, "PROC_SPECIFIC"},
		{"user specific", SHT_LOUSER, "USER_SPECIFIC"},
		{"unknown", 0x1234, "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetSType(tt.in); got != tt.want {
				t.Fatalf("GetSType(%#x) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
