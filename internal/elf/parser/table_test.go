package parser

import "testing"

func TestTableFits(t *testing.T) {
	tests := []struct {
		name      string
		dataLen   int
		offset    uint64
		count     uint16
		entrySize uint16
		want      bool
	}{
		{name: "zero count", dataLen: 0, offset: 100, count: 0, entrySize: 56, want: true},
		{name: "exact fit", dataLen: 56, offset: 0, count: 1, entrySize: 56, want: true},
		{name: "one byte short", dataLen: 55, offset: 0, count: 1, entrySize: 56, want: false},
		{name: "offset into file", dataLen: 64, offset: 8, count: 1, entrySize: 56, want: true},
		{name: "offset past end", dataLen: 64, offset: 65, count: 1, entrySize: 56, want: false},
		{name: "second entry missing", dataLen: 100, offset: 0, count: 2, entrySize: 56, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := make([]byte, tt.dataLen)
			if got := tableFits(data, tt.offset, tt.count, tt.entrySize); got != tt.want {
				t.Fatalf("tableFits() = %v, want %v", got, tt.want)
			}
		})
	}
}
