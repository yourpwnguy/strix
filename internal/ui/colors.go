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

// Some Defined Colors
var (
	Cyan        = color.New(color.FgCyan)
	Yellow      = color.New(color.FgYellow)
	BoldYellow  = color.New(color.FgYellow, color.Bold)
	Blue        = color.New(color.FgBlue)
	Red         = color.New(color.FgRed)
	BoldRed     = color.New(color.FgRed, color.Bold)
	Green       = color.New(color.FgGreen)
	Magenta     = color.New(color.FgMagenta)
	BoldMagenta = color.New(color.FgMagenta, color.Bold)
	Bold        = color.New(color.Bold)
	Reset       = color.New(color.Reset)
)
