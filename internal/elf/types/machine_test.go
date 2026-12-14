package types

import "testing"

func TestGetEMachine(t *testing.T) {
	tests := []struct {
		name string
		in   uint16
		want string
	}{
		{"none", EM_NONE, "No machine"},
		{"386", EM_386, "Intel 80386"},
		{"arm", EM_ARM, "ARM"},
		{"x86-64", EM_X86_64, "Advanced Micro Devices X86-64"},
		{"aarch64", EM_AARCH64, "ARM AARCH64"},
		{"riscv", EM_RISCV, "RISC-V"},
		{"unknown", 0xffff, "<Unknown>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetEMachine(tt.in); got != tt.want {
				t.Fatalf("GetEMachine(%#x) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
