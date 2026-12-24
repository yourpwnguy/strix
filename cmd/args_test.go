package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestCommandsRejectEmptyArgument(t *testing.T) {
	commands := []*cobra.Command{ehdrCmd, phdrCmd, shdrCmd, strtabCmd}
	args := []struct {
		name string
		arg  string
	}{
		{"empty", ""},
		{"spaces", "   "},
	}

	for _, cmd := range commands {
		for _, a := range args {
			t.Run(cmd.Name()+"/"+a.name, func(t *testing.T) {
				err := cmd.RunE(cmd, []string{a.arg})
				if err == nil || !strings.Contains(err.Error(), "provide an argument") {
					t.Fatalf("%s RunE(%q) error = %v, want an empty argument error", cmd.Name(), a.arg, err)
				}
			})
		}
	}
}
