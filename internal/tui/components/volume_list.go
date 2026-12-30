package components

import (
	"dockyard/internal/docker"

	"github.com/charmbracelet/bubbles/table"
)

func VolumeColumns() []table.Column {
	return []table.Column{
		{Title: "NAME", Width: 32},
		{Title: "DRIVER", Width: 12},
		{Title: "SCOPE", Width: 10},
		{Title: "SIZE", Width: 12},
		{Title: "MOUNTPOINT", Width: 50},
	}
}

func VolumeRows(items []docker.Volume, query string) ([]table.Row, []string) {
	rows := make([]table.Row, 0, len(items))
	ids := make([]string, 0, len(items))
	for _, v := range items {
		if !Matches(query, v.Name, v.Driver, v.Scope, v.Size, v.Mountpoint, v.Created) {
			continue
		}
		rows = append(rows, table.Row{v.Name, v.Driver, v.Scope, v.Size, v.Mountpoint})
		ids = append(ids, v.Name)
	}
	return rows, ids
}
