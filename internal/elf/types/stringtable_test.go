package types

import "testing"

func TestSectionData(t *testing.T) {
	data := []byte("0123456789abcdef")

	tests := []struct {
		name string
		sh   Elf64_Shdr
		want string
	}{
		{"valid", Elf64_Shdr{Sh_offset: 4, Sh_size: 5}, "45678"},
		{"whole file", Elf64_Shdr{Sh_offset: 0, Sh_size: uint64(len(data))}, string(data)},
		{"empty", Elf64_Shdr{Sh_offset: 8}, ""},
		{"offset past end", Elf64_Shdr{Sh_offset: 20, Sh_size: 1}, ""},
		{"size past end", Elf64_Shdr{Sh_offset: 14, Sh_size: 5}, ""},
		{"size overflow", Elf64_Shdr{Sh_offset: ^uint64(0), Sh_size: 2}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SectionData(data, &tt.sh)

			if tt.want == "" {
				if got != nil && len(got) > 0 {
					t.Fatalf("SectionData() = %q, want empty", got)
				}
				return
			}
			if string(got) != tt.want {
				t.Fatalf("SectionData() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetStringTable(t *testing.T) {
	data := []byte("0123456789abcdef")

	tests := []struct {
		name       string
		shstrndx   uint16
		shdr       []Elf64_Shdr
		want       string
		wantNonNil bool
	}{
		{"valid", 1, []Elf64_Shdr{{}, {Sh_type: SHT_STRTAB, Sh_offset: 4, Sh_size: 5}}, "45678", true},
		{"empty table", 1, []Elf64_Shdr{{}, {Sh_type: SHT_STRTAB}}, "", true},
		{"index out of range", 2, []Elf64_Shdr{{}, {Sh_type: SHT_STRTAB, Sh_offset: 4, Sh_size: 5}}, "", false},
		{"not a string table", 1, []Elf64_Shdr{{}, {Sh_type: SHT_PROGBITS, Sh_offset: 4, Sh_size: 5}}, "", false},
		{"offset past end", 1, []Elf64_Shdr{{}, {Sh_type: SHT_STRTAB, Sh_offset: 20, Sh_size: 1}}, "", false},
		{"size past end", 1, []Elf64_Shdr{{}, {Sh_type: SHT_STRTAB, Sh_offset: 14, Sh_size: 5}}, "", false},
		{"size overflow", 1, []Elf64_Shdr{{}, {Sh_type: SHT_STRTAB, Sh_offset: ^uint64(0), Sh_size: 2}}, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ehdr := &Elf64_Ehdr{E_shstrndx: tt.shstrndx}
			got := GetStringTable(data, ehdr, tt.shdr)

			if tt.wantNonNil {
				if got == nil {
					t.Fatal("GetStringTable() = nil, want a slice")
				}
				if string(got) != tt.want {
					t.Fatalf("GetStringTable() = %q, want %q", got, tt.want)
				}
				return
			}

			if got != nil {
				t.Fatalf("GetStringTable() = %q, want nil", got)
			}
		})
	}
}
