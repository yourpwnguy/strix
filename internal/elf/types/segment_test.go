package types

import "testing"

func TestSectionInSegment(t *testing.T) {
	const maxUint64 = ^uint64(0)

	load := Elf64_Phdr{
		P_type:   PT_LOAD,
		P_offset: 0x100,
		P_vaddr:  0x1000,
		P_filesz: 0x200,
		P_memsz:  0x1000,
	}

	tests := []struct {
		name string
		sh   Elf64_Shdr
		ph   Elf64_Phdr
		want bool
	}{
		{
			name: "allocated section inside load",
			sh:   Elf64_Shdr{Sh_flags: SHF_ALLOC, Sh_type: SHT_PROGBITS, Sh_offset: 0x150, Sh_size: 0x10},
			ph:   load,
			want: true,
		},
		{
			name: "section before segment",
			sh:   Elf64_Shdr{Sh_flags: SHF_ALLOC, Sh_type: SHT_PROGBITS, Sh_offset: 0x50, Sh_size: 0x10},
			ph:   load,
			want: false,
		},
		{
			name: "section past file range",
			sh:   Elf64_Shdr{Sh_flags: SHF_ALLOC, Sh_type: SHT_PROGBITS, Sh_offset: 0x2f0, Sh_size: 0x20},
			ph:   load,
			want: false,
		},
		{
			name: "nobits inside memory range",
			sh:   Elf64_Shdr{Sh_flags: SHF_ALLOC, Sh_type: SHT_NOBITS, Sh_addr: 0x1100, Sh_size: 0x100},
			ph:   load,
			want: true,
		},
		{
			name: "nobits past memory range",
			sh:   Elf64_Shdr{Sh_flags: SHF_ALLOC, Sh_type: SHT_NOBITS, Sh_addr: 0x1f00, Sh_size: 0x200},
			ph:   load,
			want: false,
		},
		{
			name: "nobits address overflow",
			sh:   Elf64_Shdr{Sh_flags: SHF_ALLOC, Sh_type: SHT_NOBITS, Sh_addr: maxUint64 - 4, Sh_size: 10},
			ph:   Elf64_Phdr{P_type: PT_LOAD, P_memsz: maxUint64},
			want: false,
		},
		{
			name: "non-allocated section on load",
			sh:   Elf64_Shdr{Sh_type: SHT_PROGBITS, Sh_offset: 0x150, Sh_size: 0x10},
			ph:   load,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SectionInSegment(tt.sh, tt.ph); got != tt.want {
				t.Fatalf("SectionInSegment() = %v, want %v", got, tt.want)
			}
		})
	}
}
