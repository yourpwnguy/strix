package types

import "testing"

func TestGetEType(t *testing.T) {
	tests := []struct {
		name      string
		eType     uint16
		hasInterp bool
		want      string
	}{
		{"none", ET_NONE, false, "NONE (No file type)"},
		{"relocatable", ET_REL, false, "REL (Relocatable file)"},
		{"executable", ET_EXEC, false, "EXEC (Executable file)"},
		{"pie", ET_DYN, true, "DYN (Position-Independent Executable file)"},
		{"shared object", ET_DYN, false, "DYN (Shared object file)"},
		{"core", ET_CORE, false, "CORE (Core file)"},
		{"os specific", ET_LOOS, false, "OS-specific (0xfe00)"},
		{"processor specific", ET_LOPROC, false, "Processor-specific (0xff00)"},
		{"unknown", 0x1234, false, "<unknown: 0x1234>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetEType(tt.eType, tt.hasInterp); got != tt.want {
				t.Fatalf("GetEType(%#x, %v) = %q, want %q", tt.eType, tt.hasInterp, got, tt.want)
			}
		})
	}
}
