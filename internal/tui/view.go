package tui

import (
	"dockyard/internal/tui/components"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	tabs := m.tabs()

	var body string
	switch {
	case m.screen == detailScreen:
		body = m.viewport.View()
	case m.page == systemPage:
		body = m.viewport.View()
	default:
		body = m.table.View()
	}

	if m.filtering {
		body = lipgloss.JoinVertical(lipgloss.Left, body, m.filter.View())
	}

	parts := []string{tabs, body}
	if m.errOpen {
		parts = append(parts, components.ErrorBanner(m.width, m.err))
	}
	parts = append(parts,
		components.StatusBar(m.width, m.statusText()),
		components.ShortcutBar(m.width, m.shortcuts()),
	)
	view := lipgloss.JoinVertical(lipgloss.Left, parts...)

	if m.pending != nil {
		view = components.Modal(m.width, m.height, m.pending.title, m.pending.confirm)
	}
	return view
}

func (m Model) shortcuts() [][]components.Shortcut {
	if m.screen == detailScreen {
		return [][]components.Shortcut{
			{
				{Key: "^X", Label: "Fechar"},
				{Key: "j/k", Label: "Linha"},
				{Key: "ctrl+d/u", Label: "Pagina"},
				{Key: "g/G", Label: "Topo/Fim"},
			},
			{
				{Key: "Esc", Label: "Voltar"},
				{Key: "q", Label: "Voltar"},
			},
		}
	}

	if m.page == systemPage {
		return [][]components.Shortcut{
			{
				{Key: "^X", Label: "Sair"},
				{Key: "^R", Label: "Atualizar"},
				{Key: "Tab", Label: "Aba"},
				{Key: "j/k", Label: "Navegar"},
			},
			{
				{Key: "g/G", Label: "Topo/Fim"},
				{Key: "1-5", Label: "Ir para aba"},
			},
		}
	}

	if m.filtering {
		return [][]components.Shortcut{
			{
				{Key: "Enter", Label: "Aplicar"},
				{Key: "Esc", Label: "Cancelar"},
			},
			{
				{Key: "j/k", Label: "Navegar na lista"},
			},
		}
	}

	first := []components.Shortcut{
		{Key: "^X", Label: "Sair"},
		{Key: "^W", Label: "Filtrar"},
		{Key: "^O", Label: "Inspect"},
		{Key: "^R", Label: "Atualizar"},
		{Key: "Tab", Label: "Aba"},
	}

	second := []components.Shortcut{
		{Key: "j/k", Label: "Navegar"},
		{Key: "g/G", Label: "Topo/Fim"},
		{Key: "d", Label: "Remover"},
		{Key: "1-5", Label: "Abas"},
	}

	if m.page == containersPage {
		second = append(second,
			components.Shortcut{Key: "s", Label: "Start/Stop"},
			components.Shortcut{Key: "r", Label: "Restart"},
			components.Shortcut{Key: "l", Label: "Logs"},
			components.Shortcut{Key: "a", Label: "All"},
		)
	}

	return [][]components.Shortcut{first, second}
}
