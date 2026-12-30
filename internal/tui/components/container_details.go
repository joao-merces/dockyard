package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func RenderDetails(title, body string, width, height int) string {
	header := DetailTitleStyle.Width(width).Render(" " + title)
	return lipgloss.JoinVertical(lipgloss.Left, header, body)
}

func DetailText(title, body string) string {
	line := strings.Repeat("-", 60)
	return title + "\n" + line + "\n" + body
}
