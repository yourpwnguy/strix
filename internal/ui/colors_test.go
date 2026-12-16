package ui

import (
	"strings"
	"testing"

	"github.com/fatih/color"
)

func TestErrorPrefix(t *testing.T) {
	old := color.NoColor
	t.Cleanup(func() { color.NoColor = old })

	color.NoColor = true
	if got := ErrorPrefix(); got != "[ERR]" {
		t.Fatalf("ErrorPrefix() with colors off = %q, want [ERR]", got)
	}

	color.NoColor = false
	got := ErrorPrefix()
	if !strings.Contains(got, "ERR") || !strings.Contains(got, "\033[") {
		t.Fatalf("ErrorPrefix() with colors on = %q, want an ANSI prefix", got)
	}
}
