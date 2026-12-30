package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Shortcut struct {
	Key   string
	Label string
}

var (
	TabStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#9CA3AF")).Padding(0, 2)
	ActiveTabStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#1D4ED8")).Bold(true).Padding(0, 2)
	StatusStyle      = lipgloss.NewStyle().Reverse(true).Padding(0, 1)
	ErrorStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#B91C1C")).Padding(0, 1)
	ErrorHintStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FECACA")).Background(lipgloss.Color("#B91C1C")).Padding(0, 1)
	ShortcutBarStyle = lipgloss.NewStyle().Reverse(true)
	ShortcutKeyStyle = lipgloss.NewStyle().Bold(true)
	FilterStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#E0AF68"))
	ModalStyle       = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(lipgloss.Color("#FFFFFF")).
				Background(lipgloss.Color("#1D4ED8")).
				Foreground(lipgloss.Color("#FFFFFF")).
				Padding(1, 2)
	DetailTitleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#1D4ED8")).Bold(true).Padding(0, 1)
)

func StatusBar(width int, status string) string {
	return StatusStyle.Width(width).Render(" " + status)
}

func ErrorBanner(width int, err error) string {
	if err == nil {
		return ""
	}
	message := ErrorStyle.Width(width).Render(" Erro: " + err.Error())
	hint := ErrorHintStyle.Width(width).Render(" Pressione qualquer tecla para fechar")
	return lipgloss.JoinVertical(lipgloss.Left, message, hint)
}

func ShortcutBar(width int, rows [][]Shortcut) string {
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		parts := make([]string, 0, len(row))
		for _, s := range row {
			parts = append(parts, ShortcutKeyStyle.Render(s.Key)+" "+s.Label)
		}
		line := strings.Join(parts, "   ")
		if visibleWidth(line) < width {
			line += strings.Repeat(" ", width-visibleWidth(line))
		}
		lines = append(lines, ShortcutBarStyle.Render(line))
	}
	return strings.Join(lines, "\n")
}

func Modal(width, height int, title, confirm string) string {
	box := ModalStyle.Render(title + "\n\n" + confirm + "\n\n[y] confirmar   [n] cancelar")
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box, lipgloss.WithWhitespaceChars(" "))
}

func visibleWidth(s string) int {
	return lipgloss.Width(s)
}
