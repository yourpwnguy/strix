package parser

import (
	"strings"
	"testing"

	"github.com/yourpwnguy/strix/internal/elf/types"
)

func validHeader() []byte {
	data := make([]byte, 64)
	copy(data, "\x7fELF")
	data[4] = types.ELFCLASS64
	data[5] = types.ELFDATA2LSB
	data[6] = types.EV_CURRENT
	data[20] = types.EV_CURRENT
	data[52] = 64
	return data
}

func TestParseELFHeader(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		hdr, err := ParseELFHeader(validHeader())
		if err != nil {
			t.Fatalf("ParseELFHeader() error = %v", err)
		}
		if hdr == nil {
			t.Fatal("ParseELFHeader() returned nil header")
		}
	})

	t.Run("too small", func(t *testing.T) {
		_, err := ParseELFHeader(validHeader()[:63])
		if err == nil || !strings.Contains(err.Error(), "too small") {
			t.Fatalf("ParseELFHeader() error = %v, want a size error", err)
		}
	})

	t.Run("bad magic", func(t *testing.T) {
		data := validHeader()
		data[0] = 0
		_, err := ParseELFHeader(data)
		if err == nil || !strings.Contains(err.Error(), "magic") {
			t.Fatalf("ParseELFHeader() error = %v, want a magic error", err)
		}
	})

	t.Run("32-bit", func(t *testing.T) {
		data := validHeader()
		data[4] = types.ELFCLASS32
		_, err := ParseELFHeader(data)
		if err == nil || !strings.Contains(err.Error(), "ELF32") {
			t.Fatalf("ParseELFHeader() error = %v, want an ELF32 error", err)
		}
	})

	t.Run("big endian", func(t *testing.T) {
		data := validHeader()
		data[5] = types.ELFDATA2MSB
		_, err := ParseELFHeader(data)
		if err == nil || !strings.Contains(err.Error(), "Big endian") {
			t.Fatalf("ParseELFHeader() error = %v, want a big endian error", err)
		}
	})

	t.Run("bad version", func(t *testing.T) {
		data := validHeader()
		data[6] = 0
		_, err := ParseELFHeader(data)
		if err == nil || !strings.Contains(err.Error(), "version") {
			t.Fatalf("ParseELFHeader() error = %v, want a version error", err)
		}
	})

	t.Run("bad object version", func(t *testing.T) {
		data := validHeader()
		data[20] = 2
		_, err := ParseELFHeader(data)
		if err == nil || !strings.Contains(err.Error(), "object version") {
			t.Fatalf("ParseELFHeader() error = %v, want an object version error", err)
		}
	})

	t.Run("bad header size", func(t *testing.T) {
		data := validHeader()
		data[52] = 0
		_, err := ParseELFHeader(data)
		if err == nil || !strings.Contains(err.Error(), "header size") {
			t.Fatalf("ParseELFHeader() error = %v, want a header size error", err)
		}
	})
}
