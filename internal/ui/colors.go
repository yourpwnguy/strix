package ui

import "github.com/fatih/color"

// ErrorPrefix returns the [ERR] marker used for command errors. It falls back
// to plain text when colors are disabled, so piped output stays clean.
func ErrorPrefix() string {
	if color.NoColor {
		return "[ERR]"
	}

	return "\033[0m[" + color.RedString("ERR") + "]"
}

// Color styles used by the formatters. Each family usually marks one kind
// of field so the output stays consistent across commands.
var (
	// Cyan marks labels and section names.
	Cyan = color.New(color.FgCyan)
	// Yellow marks types, flags, and alignments.
	Yellow = color.New(color.FgYellow)
	// Blue marks byte sizes and read permissions.
	Blue = color.New(color.FgBlue)
	// Red marks table indices, execute permissions, and AMD machines.
	Red = color.New(color.FgRed)
	// Green marks most values, like addresses, offsets, and counts.
	Green = color.New(color.FgGreen)
	// Magenta marks table headers and magic bytes.
	Magenta = color.New(color.FgMagenta)
	// Bold marks the main title.
	Bold = color.New(color.Bold)
)
