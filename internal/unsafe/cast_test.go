package unsafe

import "testing"

func TestHasValidMagic(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want bool
	}{
		{"valid", []byte("\x7fELF"), true},
		{"trailing data", []byte("\x7fELFrest"), true},
		{"bad magic", []byte("\x00ELF"), false},
		{"short", []byte("\x7fEL"), false},
		{"nil", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasValidMagic(tt.data); got != tt.want {
				t.Fatalf("HasValidMagic(%q) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}

func TestHasMinimumSize(t *testing.T) {
	if !HasMinimumSize(make([]byte, 64)) {
		t.Fatal("HasMinimumSize(64 bytes) = false, want true")
	}
	if HasMinimumSize(make([]byte, 63)) {
		t.Fatal("HasMinimumSize(63 bytes) = true, want false")
	}
	if HasMinimumSize(nil) {
		t.Fatal("HasMinimumSize(nil) = true, want false")
	}
}

func TestCastHeader(t *testing.T) {
	data := make([]byte, 64)
	copy(data, "\x7fELF")

	hdr := CastHeader(data)
	want := [4]uint8{0x7f, 'E', 'L', 'F'}
	if hdr.E_ident.FileIdn != want {
		t.Fatalf("CastHeader() magic = %x, want %x", hdr.E_ident.FileIdn, want)
	}
}
