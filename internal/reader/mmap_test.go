package reader

import (
	"os"
	"path/filepath"
	"strings"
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

	if got := r.Size(); got != 5 {
		t.Fatalf("Size() = %d, want 5", got)
	}
	if got := string(r.Bytes()); got != "hello" {
		t.Fatalf("Bytes() = %q, want %q", got, "hello")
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

	t.Run("empty file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "empty")
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
		_, err := Open(path)
		if err == nil || !strings.Contains(err.Error(), "empty") {
			t.Fatalf("Open() error = %v, want an empty file error", err)
		}
	})
}
