package reader

import (
	"fmt"
	"os"
	"syscall"
)

// MmapReader provides memory-mapped read-only access to files.
type MmapReader struct {
	f      *os.File
	data   []byte
	size   int64
	locked bool
}

// Open memory-maps a file and returns a ready-to-use reader.
func Open(path string) (*MmapReader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}

	// File metadata
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("stat: %w", err)
	}

	if !fi.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("not a regular file: %s", path)
	}

	// Size validation
	size := fi.Size()
	if size == 0 {
		f.Close()
		return nil, fmt.Errorf("file is empty")
	}

	if int64(int(size)) != size {
		f.Close()
		return nil, fmt.Errorf("file too large to map: %d bytes", size)
	}

	// Memory map the file
	data, err := syscall.Mmap(
		int(f.Fd()),
		0,
		int(size),
		syscall.PROT_READ,
		syscall.MAP_SHARED|syscall.MAP_POPULATE, // ELF files are usually small, load it all
	)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("mmap: %w", err)
	}

	// Lock pages in memory for critical binaries. This is best effort.
	locked := syscall.Mlock(data) == nil

	// Tell kernel we will read sequentially
	_ = syscall.Madvise(data, syscall.MADV_SEQUENTIAL|syscall.MADV_WILLNEED)

	// Storing for cleanup
	return &MmapReader{
		f:      f,
		data:   data,
		size:   size,
		locked: locked,
	}, nil
}

// Returns the raw byte data
func (m *MmapReader) Bytes() []byte {
	return m.data
}

// Returns the total byte count
func (m *MmapReader) Size() int64 {
	return m.size
}

// Close releases the mapping and file handle. It returns the first cleanup
// error, and is safe to call more than once.
func (m *MmapReader) Close() error {
	var err error

	if m.data != nil {
		if m.locked {
			_ = syscall.Munlock(m.data)
			m.locked = false
		}
		if unmapErr := syscall.Munmap(m.data); unmapErr != nil {
			err = fmt.Errorf("munmap: %w", unmapErr)
		}
		m.data = nil
		m.size = 0
	}

	if m.f != nil {
		if closeErr := m.f.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close: %w", closeErr)
		}
		m.f = nil
	}

	return err
}

// Compile-Time Interface Check
var _ BinaryReader = (*MmapReader)(nil)
