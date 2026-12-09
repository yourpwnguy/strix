package elf

import (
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
