package output

import (
	"os"

	"golang.org/x/term"
)

// IsInteractive returns true if stdout is a terminal
func IsInteractive() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}

// DefaultFormat returns "table" for TTY, "json" for non-TTY
func DefaultFormat() string {
	if IsInteractive() {
		return "table"
	}
	return "json"
}

// ResolveFormat returns the effective output format.
// If the user provided an explicit flag, use that; otherwise auto-detect.
func ResolveFormat(flag string) string {
	if flag != "" {
		return flag
	}
	return DefaultFormat()
}
