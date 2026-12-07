package reader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMmapReaderClose(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	r, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	if err := r.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if got := r.Size(); got != 0 {
		t.Fatalf("Size() after Close() = %d, want 0", got)
	}
	if got := r.Bytes(); got != nil {
		t.Fatalf("Bytes() after Close() = %v, want nil", got)
	}

	// Closing an already closed reader should be a no-op.
	if err := r.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}
}
