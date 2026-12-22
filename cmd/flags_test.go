package cmd

import "testing"

func TestFlags(t *testing.T) {
	t.Run("no-color", func(t *testing.T) {
		f := rootCmd.PersistentFlags().Lookup("no-color")
		if f == nil {
			t.Fatal("root command is missing the --no-color flag")
		}
		if f.DefValue != "false" {
			t.Fatalf("--no-color default = %q, want false", f.DefValue)
		}
	})

	t.Run("wide", func(t *testing.T) {
		f := shdrCmd.Flags().Lookup("wide")
		if f == nil {
			t.Fatal("shdr command is missing the --wide flag")
		}
		if f.DefValue != "false" {
			t.Fatalf("--wide default = %q, want false", f.DefValue)
		}
	})
}
