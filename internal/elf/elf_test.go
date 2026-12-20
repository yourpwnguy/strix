package elf

import (
	"encoding/binary"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yourpwnguy/strix/internal/elf/types"
)

type fakeReader struct {
	data   []byte
	closed bool
}

func (r *fakeReader) Bytes() []byte { return r.data }
func (r *fakeReader) Size() int64   { return int64(len(r.data)) }

func (r *fakeReader) Close() error {
	r.closed = true
	r.data = nil
	return nil
}

func testHeader() []byte {
	data := make([]byte, 64)
	copy(data, "\x7fELF")
	data[4] = types.ELFCLASS64
	data[5] = types.ELFDATA2LSB
	data[6] = types.EV_CURRENT
	data[20] = types.EV_CURRENT
	data[52] = 64
	return data
}

// testELF builds a minimal ELF with one empty program header and one empty
// section header so the cached parse paths can be exercised.
func testELF() []byte {
	data := make([]byte, 64+56+64)
	copy(data, testHeader())
	binary.LittleEndian.PutUint64(data[32:], 64)
	binary.LittleEndian.PutUint64(data[40:], 64+56)
	binary.LittleEndian.PutUint16(data[54:], 56)
	binary.LittleEndian.PutUint16(data[56:], 1)
	binary.LittleEndian.PutUint16(data[58:], 64)
	binary.LittleEndian.PutUint16(data[60:], 1)
	return data
}

func TestOpenErrors(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		_, err := Open(filepath.Join(t.TempDir(), "missing"))
		if err == nil || !strings.Contains(err.Error(), "open") {
			t.Fatalf("Open() error = %v, want an open error", err)
		}
	})

	t.Run("directory", func(t *testing.T) {
		_, err := Open(t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "regular file") {
			t.Fatalf("Open() error = %v, want a regular file error", err)
		}
	})
}

func TestCachedHeaders(t *testing.T) {
	r := &fakeReader{data: testELF()}
	p, err := NewELFParser(r)
	if err != nil {
		t.Fatalf("NewELFParser() error = %v", err)
	}

	hdr1, err := p.ELFHeader()
	if err != nil {
		t.Fatalf("ELFHeader() error = %v", err)
	}
	hdr2, err := p.ELFHeader()
	if err != nil {
		t.Fatalf("second ELFHeader() error = %v", err)
	}
	if hdr1 != hdr2 {
		t.Fatal("ELFHeader() returned a different pointer on the second call")
	}

	phdr1, err := p.ProgramHeaders()
	if err != nil {
		t.Fatalf("ProgramHeaders() error = %v", err)
	}
	phdr2, err := p.ProgramHeaders()
	if err != nil {
		t.Fatalf("second ProgramHeaders() error = %v", err)
	}
	if &phdr1[0] != &phdr2[0] {
		t.Fatal("ProgramHeaders() did not return the cached slice")
	}

	shdr1, err := p.SectionHeaders()
	if err != nil {
		t.Fatalf("SectionHeaders() error = %v", err)
	}
	shdr2, err := p.SectionHeaders()
	if err != nil {
		t.Fatalf("second SectionHeaders() error = %v", err)
	}
	if &shdr1[0] != &shdr2[0] {
		t.Fatal("SectionHeaders() did not return the cached slice")
	}
}

func TestCloseClearsCachedHeaders(t *testing.T) {
	r := &fakeReader{data: testHeader()}
	p, err := NewELFParser(r)
	if err != nil {
		t.Fatalf("NewELFParser() error = %v", err)
	}

	if _, err := p.ELFHeader(); err != nil {
		t.Fatalf("ELFHeader() error = %v", err)
	}

	if err := p.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if !r.closed {
		t.Fatal("Close() did not close the reader")
	}
	if _, err := p.ELFHeader(); err == nil {
		t.Fatal("ELFHeader() after Close() returned no error")
	}
	if got := p.Data(); got != nil {
		t.Fatalf("Data() after Close() = %v, want nil", got)
	}
	if err := p.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}
}
