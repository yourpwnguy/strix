package types

import "testing"

func TestCstring(t *testing.T) {
	tests := []struct {
		name   string
		table  []byte
		offset uint32
		want   string
	}{
		{"nil table", nil, 0, ""},
		{"empty string", []byte{0}, 0, ""},
		{"normal", []byte("hello\x00"), 0, "hello"},
		{"embedded nul", []byte("foo\x00bar\x00"), 0, "foo"},
		{"offset into table", []byte("skip\x00value\x00"), 5, "value"},
		{"offset at end", []byte("data"), 4, ""},
		{"offset past end", []byte("data"), 10, ""},
		{"no terminator", []byte("data"), 0, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Cstring(tt.table, tt.offset); got != tt.want {
				t.Fatalf("Cstring(%q, %d) = %q, want %q", tt.table, tt.offset, got, tt.want)
			}
		})
	}
}
