package components

import (
	"dockyard/internal/docker"

	"github.com/charmbracelet/bubbles/table"
)

func NetworkColumns() []table.Column {
	return []table.Column{
		{Title: "ID", Width: 12},
		{Title: "NAME", Width: 24},
		{Title: "DRIVER", Width: 14},
		{Title: "SCOPE", Width: 12},
		{Title: "SUBNETS", Width: 36},
	}
}

func NetworkRows(items []docker.Network, query string) ([]table.Row, []string) {
	rows := make([]table.Row, 0, len(items))
	ids := make([]string, 0, len(items))
	for _, n := range items {
		if !Matches(query, n.ID, n.Name, n.Driver, n.Scope, n.Subnets) {
			continue
		}
		rows = append(rows, table.Row{n.ID, n.Name, n.Driver, n.Scope, n.Subnets})
		ids = append(ids, n.ID)
	}
	return rows, ids
}
