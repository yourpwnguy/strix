package format

import (
	"strings"
	"testing"
)

func TestFormatStringTable(t *testing.T) {
	disableColor(t)

	t.Run("normal table", func(t *testing.T) {
		// The second entry sits at offset 27 so the test covers hex
		// formatting, which readelf uses for these offsets.
		out := formatStringTable(".strtab", []byte("\x00main\x00xxxxxxxxxxxxxxxxxxxx\x00strlen"))

		for _, want := range []string{
			"String dump of section '.strtab':",
			"[     1]  main",
			"[    1b]  strlen",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("formatStringTable() missing %q\noutput:\n%s", want, out)
			}
		}
		if strings.Contains(out, "[     0]") {
			t.Errorf("formatStringTable() printed an empty entry at offset 0:\n%s", out)
		}
	})

	t.Run("empty table", func(t *testing.T) {
		out := formatStringTable(".strtab", nil)
		if !strings.Contains(out, "The section is empty.") {
			t.Errorf("formatStringTable() missing empty notice:\n%s", out)
		}
		if strings.Contains(out, "[") {
			t.Errorf("formatStringTable() printed entries for an empty table:\n%s", out)
		}
	})

	t.Run("unterminated tail", func(t *testing.T) {
		out := formatStringTable(".dynstr", []byte("\x00noterminator"))
		if !strings.Contains(out, "[     1]  noterminator") {
			t.Errorf("formatStringTable() dropped the unterminated tail string:\n%s", out)
		}
	})
}
