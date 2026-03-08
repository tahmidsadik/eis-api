package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Print outputs data in the specified format to stdout.
// For "json" it marshals the data directly.
// For "table" it expects the caller to use PrintTable instead.
func PrintJSON(data any) error {
	return WriteJSON(os.Stdout, data)
}

// WriteJSON writes JSON to the given writer
func WriteJSON(w io.Writer, data any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

// PrintMessage prints a simple styled message for human output
func PrintMessage(format string, args ...any) {
	fmt.Printf(format+"\n", args...)
}

// PrintError prints an error message to stderr
func PrintError(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "Error: "+format+"\n", args...)
}
