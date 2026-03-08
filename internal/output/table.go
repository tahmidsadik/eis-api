package output

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("12")). // bright blue
			PaddingRight(2)

	cellStyle = lipgloss.NewStyle().
			PaddingRight(2)

	activeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10")) // green
)

// Column defines a table column
type Column struct {
	Header string
	Width  int // 0 = auto
}

// PrintTable renders a styled table to stdout
func PrintTable(columns []Column, rows [][]string) {
	if len(rows) == 0 {
		fmt.Fprintln(os.Stdout, "No results found.")
		return
	}

	// Calculate column widths (auto-size based on content)
	widths := make([]int, len(columns))
	for i, col := range columns {
		if col.Width > 0 {
			widths[i] = col.Width
		} else {
			widths[i] = len(col.Header)
		}
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Cap column widths at reasonable max
	for i := range widths {
		if widths[i] > 60 {
			widths[i] = 60
		}
	}

	// Print header
	var headerParts []string
	for i, col := range columns {
		headerParts = append(headerParts, headerStyle.Width(widths[i]).Render(col.Header))
	}
	fmt.Fprintln(os.Stdout, strings.Join(headerParts, ""))

	// Print separator
	var sepParts []string
	for _, w := range widths {
		sepParts = append(sepParts, strings.Repeat("─", w+2))
	}
	fmt.Fprintln(os.Stdout, lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(strings.Join(sepParts, "")))

	// Print rows
	for _, row := range rows {
		var parts []string
		for i, cell := range row {
			if i < len(widths) {
				parts = append(parts, cellStyle.Width(widths[i]).Render(cell))
			}
		}
		fmt.Fprintln(os.Stdout, strings.Join(parts, ""))
	}
}

// ActiveMarker returns a styled "*" for the active item or empty string
func ActiveMarker(active bool) string {
	if active {
		return activeStyle.Render("*")
	}
	return " "
}
