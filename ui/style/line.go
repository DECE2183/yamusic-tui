package style

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var singleLine = strings.NewReplacer("\r", " ", "\n", " ", "\t", " ")

func ClipLine(text string, width int) string {
	return ansi.Truncate(singleLine.Replace(text), max(0, width), "…")
}

func FitLine(text string, width int) string {
	line := ClipLine(text, width)
	return line + strings.Repeat(" ", max(0, width-lipgloss.Width(line)))
}
