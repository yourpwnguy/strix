package types

import (
	"testing"

	"github.com/fatih/color"
)

func TestGetPFlags(t *testing.T) {
	old := color.NoColor
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = old })

	tests := []struct {
		name  string
		flags uint32
		want  string
	}{
		{"none", 0, "      "},
		{"read", PF_R, "R     "},
		{"write", PF_W, "  W   "},
		{"execute", PF_X, "    E "},
		{"read write", PF_R | PF_W, "R W   "},
		{"all", PF_R | PF_W | PF_X, "R W E "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetPFlags(tt.flags); got != tt.want {
				t.Fatalf("GetPFlags(%#x) = %q, want %q", tt.flags, got, tt.want)
			}
		})
	}
}
