package types

import "testing"

func TestGetInterpreter(t *testing.T) {
	interp := []byte("/lib64/ld-linux-x86-64.so.2\x00")
	padded := []byte("/lib64/ld-linux-x86-64.so.2\x00padding")

	tests := []struct {
		name string
		phdr []Elf64_Phdr
		data []byte
		want string
	}{
		{
			name: "valid",
			phdr: []Elf64_Phdr{{P_type: PT_INTERP, P_offset: 0, P_filesz: uint64(len(interp))}},
			data: interp,
			want: "/lib64/ld-linux-x86-64.so.2",
		},
		{
			name: "no interp segment",
			phdr: []Elf64_Phdr{{P_type: PT_LOAD}},
			data: interp,
			want: "<Interpreter not available>",
		},
		{
			name: "empty string",
			phdr: []Elf64_Phdr{{P_type: PT_INTERP, P_offset: 0, P_filesz: 1}},
			data: []byte{0},
			want: "<Empty interpreter>",
		},
		{
			name: "padding after terminator",
			phdr: []Elf64_Phdr{{P_type: PT_INTERP, P_offset: 0, P_filesz: uint64(len(padded))}},
			data: padded,
			want: "/lib64/ld-linux-x86-64.so.2",
		},
		{
			name: "offset past end",
			phdr: []Elf64_Phdr{{P_type: PT_INTERP, P_offset: 10, P_filesz: 4}},
			data: []byte("short"),
			want: "<Invalid interpreter offset>",
		},
		{
			name: "zero length",
			phdr: []Elf64_Phdr{{P_type: PT_INTERP, P_offset: 0, P_filesz: 0}},
			data: interp,
			want: "<Invalid interpreter offset>",
		},
		{
			name: "no terminator",
			phdr: []Elf64_Phdr{{P_type: PT_INTERP, P_offset: 0, P_filesz: uint64(len("/lib/ld.so"))}},
			data: []byte("/lib/ld.so"),
			want: "/lib/ld.so",
		},
		{
			name: "size overflow",
			phdr: []Elf64_Phdr{{P_type: PT_INTERP, P_offset: ^uint64(0) - 1, P_filesz: 10}},
			data: interp,
			want: "<Invalid interpreter offset>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetInterpreter(tt.phdr, tt.data); got != tt.want {
				t.Fatalf("GetInterpreter() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHasInterpreter(t *testing.T) {
	if HasInterpreter(nil) {
		t.Fatal("HasInterpreter(nil) = true, want false")
	}
	if HasInterpreter([]Elf64_Phdr{{P_type: PT_LOAD}}) {
		t.Fatal("HasInterpreter() = true without a PT_INTERP segment")
	}
	if !HasInterpreter([]Elf64_Phdr{{P_type: PT_LOAD}, {P_type: PT_INTERP}}) {
		t.Fatal("HasInterpreter() = false with a PT_INTERP segment")
	}
}
