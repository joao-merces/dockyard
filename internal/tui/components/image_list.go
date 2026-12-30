package components

import (
	"dockyard/internal/docker"

	"github.com/charmbracelet/bubbles/table"
)

func ImageColumns() []table.Column {
	return []table.Column{
		{Title: "ID", Width: 12},
		{Title: "REPOSITORY", Width: 54},
		{Title: "SIZE", Width: 12},
		{Title: "CREATED", Width: 16},
	}
}

func ImageRows(items []docker.Image, query string) ([]table.Row, []string) {
	rows := make([]table.Row, 0, len(items))
	ids := make([]string, 0, len(items))
	for _, img := range items {
		if !Matches(query, img.ID, img.RepoTag, img.Size, img.Created) {
			continue
		}
		rows = append(rows, table.Row{img.ID, img.RepoTag, img.Size, img.Created})
		ids = append(ids, img.ID)
	}
	return rows, ids
}
