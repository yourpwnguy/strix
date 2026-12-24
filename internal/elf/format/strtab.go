package format

import (
	"fmt"
	"strings"

	"github.com/yourpwnguy/strix/internal/elf/types"
	"github.com/yourpwnguy/strix/internal/ui"
)

// PrintStringTable displays the strings stored in a string table section.
func PrintStringTable(name string, data []byte) {
	fmt.Print(formatStringTable(name, data))
}

// formatStringTable builds the string dump output. Offsets point at the first
// byte of each string, the same numbering readelf uses.
func formatStringTable(name string, data []byte) string {
	var sb strings.Builder
	sb.Grow(64 + len(data)*16)

	sb.WriteString(ui.Magenta.Sprintf("\nString dump of section '%s':\n", name))

	if len(data) == 0 {
		sb.WriteString(ui.Cyan.Sprint("The section is empty.\n"))
		return sb.String()
	}

	for offset := 0; offset < len(data); {
		if data[offset] == 0 {
			offset++
			continue
		}

		// Cstring stops at a NUL and returns empty when the table ends
		// without one, so print the remaining bytes directly in that case.
		text := types.Cstring(data, uint32(offset))
		if text == "" {
			text = string(data[offset:])
		}

		sb.WriteString(ui.Red.Sprintf("  [%6x]  ", offset))
		sb.WriteString(ui.Green.Sprint(text))
		sb.WriteByte('\n')

		// Skip past this string and its NUL terminator.
		offset += len(text) + 1
	}
	return sb.String()
}
