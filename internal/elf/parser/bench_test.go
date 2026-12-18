package parser

import (
	"testing"

	"github.com/yourpwnguy/strix/internal/elf/types"
)

var (
	benchHeader *types.Elf64_Ehdr
	benchPhdrs  []types.Elf64_Phdr
	benchShdrs  []types.Elf64_Shdr
)

func BenchmarkParseELFHeader(b *testing.B) {
	data := validHeader()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		hdr, err := ParseELFHeader(data)
		if err != nil {
			b.Fatal(err)
		}
		benchHeader = hdr
	}
}

func BenchmarkParseProgramHeaders(b *testing.B) {
	ehdr := &types.Elf64_Ehdr{E_phnum: 15, E_phentsize: 56, E_phoff: 64}
	data := make([]byte, 64+15*56)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		phdr, err := ParseProgramHeaders(data, ehdr)
		if err != nil {
			b.Fatal(err)
		}
		benchPhdrs = phdr
	}
}

func BenchmarkParseSectionHeaders(b *testing.B) {
	ehdr := &types.Elf64_Ehdr{E_shnum: 29, E_shentsize: 64, E_shoff: 64, E_shstrndx: 0}
	data := make([]byte, 64+29*64)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		shdr, err := ParseSectionHeaders(data, ehdr)
		if err != nil {
			b.Fatal(err)
		}
		benchShdrs = shdr
	}
}
