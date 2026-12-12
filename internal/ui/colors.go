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
	Cyan    = color.New(color.FgCyan)
	Yellow  = color.New(color.FgYellow)
	Blue    = color.New(color.FgBlue)
	Red     = color.New(color.FgRed)
	Green   = color.New(color.FgGreen)
	Magenta = color.New(color.FgMagenta)
	Bold    = color.New(color.Bold)
)
