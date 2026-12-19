package types

import "testing"

func TestGetEiClass(t *testing.T) {
	tests := []struct {
		name string
		in   uint8
		want string
	}{
		{"32-bit", ELFCLASS32, "ELF32"},
		{"64-bit", ELFCLASS64, "ELF64"},
		{"unknown", 0xfe, "<Unknown>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetEiClass(tt.in); got != tt.want {
				t.Fatalf("GetEiClass(%d) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestGetEiData(t *testing.T) {
	tests := []struct {
		name string
		in   uint8
		want string
	}{
		{"little endian", ELFDATA2LSB, "2's complement, little endian"},
		{"big endian", ELFDATA2MSB, "2's complement, big endian"},
		{"unknown", 0xfe, "<Unknown>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetEiData(tt.in); got != tt.want {
				t.Fatalf("GetEiData(%d) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestGetEiOSABI(t *testing.T) {
	tests := []struct {
		name string
		in   uint8
		want string
	}{
		{"system v", ELFOSABI_NONE, "UNIX - System V"},
		{"hpux", ELFOSABI_HPUX, "UNIX - HP-UX"},
		{"netbsd", ELFOSABI_NETBSD, "UNIX - NetBSD"},
		{"gnu", ELFOSABI_LINUX, "UNIX - GNU"},
		{"solaris", ELFOSABI_SOLARIS, "UNIX - Solaris"},
		{"aix", ELFOSABI_AIX, "UNIX - AIX"},
		{"irix", ELFOSABI_IRIX, "UNIX - IRIX"},
		{"freebsd", ELFOSABI_FREEBSD, "UNIX - FreeBSD"},
		{"tru64", ELFOSABI_TRU64, "UNIX - TRU64"},
		{"modesto", ELFOSABI_MODESTO, "Novell - Modesto"},
		{"openbsd", ELFOSABI_OPENBSD, "UNIX - OpenBSD"},
		{"standalone", ELFOSABI_STANDALONE, "Standalone"},
		{"unknown", 0xfe, "<Unknown>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetEiOSABI(tt.in); got != tt.want {
				t.Fatalf("GetEiOSABI(%d) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
