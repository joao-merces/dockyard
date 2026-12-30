package components

import (
	"strings"

	"dockyard/internal/docker"

	"github.com/charmbracelet/bubbles/table"
)

func ContainerColumns() []table.Column {
	return []table.Column{
		{Title: "ID", Width: 12},
		{Title: "NAME", Width: 24},
		{Title: "IMAGE", Width: 30},
		{Title: "STATE", Width: 10},
		{Title: "STATUS", Width: 22},
		{Title: "PORTS", Width: 26},
	}
}

func ContainerRows(items []docker.Container, query string) ([]table.Row, []string) {
	rows := make([]table.Row, 0, len(items))
	ids := make([]string, 0, len(items))
	for _, c := range items {
		if !Matches(query, c.ID, c.Names, c.Image, c.State, c.Status, c.Ports) {
			continue
		}
		rows = append(rows, table.Row{c.ID, c.Names, c.Image, c.State, c.Status, c.Ports})
		ids = append(ids, c.ID)
	}
	return rows, ids
}

func Matches(query string, fields ...string) bool {
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(strings.Join(fields, " ")), strings.ToLower(query))
}
