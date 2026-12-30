package tui

import (
	"context"
	"fmt"
	"time"

	"dockyard/configs"
	"dockyard/internal/docker"
	"dockyard/internal/tui/components"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type page int

const (
	containersPage page = iota
	imagesPage
	volumesPage
	networksPage
	systemPage
)

type screen int

const (
	listScreen screen = iota
	detailScreen
)

type containersMsg struct{ items []docker.Container }
type imagesMsg struct{ items []docker.Image }
type volumesMsg struct{ items []docker.Volume }
type networksMsg struct{ items []docker.Network }
type systemMsg struct{ body string }
type detailMsg struct {
	title string
	body  string
}
type doneMsg struct{ message string }
type errMsg struct{ err error }
type tickMsg struct{}

type pending struct {
	title   string
	confirm string
	run     func(context.Context) error
	success string
}

type Model struct {
	svc          *docker.Service
	cfg          configs.Config
	all          bool
	page         page
	screen       screen
	table        table.Model
	filter       textinput.Model
	viewport     viewport.Model
	visible      []string
	containers   []docker.Container
	images       []docker.Image
	volumes      []docker.Volume
	networks     []docker.Network
	system       string
	filtering    bool
	pending      *pending
	status       string
	statusSticky bool
	err          error
	errOpen      bool
	width        int
	height       int
	detailTitle  string
}

func New(svc *docker.Service, cfg configs.Config) Model {
	km := table.DefaultKeyMap()
	km.HalfPageUp = key.NewBinding(key.WithKeys("ctrl+u"))
	km.HalfPageDown = key.NewBinding(key.WithKeys("ctrl+d"))

	styles := table.DefaultStyles()
	styles.Header = styles.Header.Bold(true).Underline(true)
	styles.Selected = styles.Selected.Reverse(true)
	styles.Cell = styles.Cell.Padding(0, 1)

	tbl := table.New(
		table.WithColumns(components.ContainerColumns()),
		table.WithHeight(17),
		table.WithWidth(80),
		table.WithFocused(true),
		table.WithKeyMap(km),
		table.WithStyles(styles),
	)

	inp := textinput.New()
	inp.Placeholder = "filtrar..."
	inp.Prompt = "/ "
	inp.PromptStyle = components.FilterStyle

	m := Model{
		svc:      svc,
		cfg:      cfg,
		all:      cfg.AllContainers,
		table:    tbl,
		filter:   inp,
		viewport: viewport.New(80, 17),
		status:   "conectando ao Docker...",
		width:    80,
		height:   24,
	}
	m.resize()
	return m
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.reload(), tickCmd(m.cfg.RefreshInterval))
}

func (m Model) reload() tea.Cmd {
	return tea.Batch(
		m.loadContainers(),
		m.loadImages(),
		m.loadVolumes(),
		m.loadNetworks(),
		m.loadSystem(),
	)
}

func (m *Model) resize() {
	overhead := 4
	if m.filtering {
		overhead++
	}
	if m.errOpen {
		overhead += 2
	}
	bodyHeight := max(3, m.height-overhead)
	m.table.SetWidth(m.width)
	m.table.SetHeight(bodyHeight)
	m.viewport.Width = m.width
	m.viewport.Height = bodyHeight
}

func (m *Model) setColumns() {
	m.table.SetRows(nil)
	switch m.page {
	case containersPage:
		m.table.SetColumns(components.ContainerColumns())
	case imagesPage:
		m.table.SetColumns(components.ImageColumns())
	case volumesPage:
		m.table.SetColumns(components.VolumeColumns())
	case networksPage:
		m.table.SetColumns(components.NetworkColumns())
	}
}

func (m *Model) syncRows() {
	query := m.filter.Value()
	cursor := m.table.Cursor()

	var rows []table.Row
	var ids []string

	switch m.page {
	case containersPage:
		rows, ids = components.ContainerRows(m.containers, query)
	case imagesPage:
		rows, ids = components.ImageRows(m.images, query)
	case volumesPage:
		rows, ids = components.VolumeRows(m.volumes, query)
	case networksPage:
		rows, ids = components.NetworkRows(m.networks, query)
	}

	m.visible = ids
	m.table.SetRows(rows)

	if len(m.visible) == 0 {
		m.table.SetCursor(0)
		return
	}
	if cursor >= len(m.visible) {
		cursor = len(m.visible) - 1
	}
	m.table.SetCursor(cursor)
}

func (m Model) selectedID() string {
	cursor := m.table.Cursor()
	if cursor < 0 || cursor >= len(m.visible) {
		return ""
	}
	return m.visible[cursor]
}

func (m Model) selectedContainer() (string, string) {
	id := m.selectedID()
	if id == "" || m.page != containersPage {
		return "", ""
	}
	for _, c := range m.containers {
		if c.ID == id {
			return c.ID, c.State
		}
	}
	return id, ""
}

func (m Model) tabs() string {
	labels := []struct {
		p     page
		label string
	}{
		{containersPage, "[1] containers"},
		{imagesPage, "[2] images"},
		{volumesPage, "[3] volumes"},
		{networksPage, "[4] networks"},
		{systemPage, "[5] system"},
	}

	out := make([]string, 0, len(labels))
	for _, item := range labels {
		if item.p == m.page {
			out = append(out, components.ActiveTabStyle.Render(item.label))
		} else {
			out = append(out, components.TabStyle.Render(item.label))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Left, out...)
}

func (m Model) statusText() string {
	if m.page == containersPage {
		return fmt.Sprintf("%s   all=%v", m.status, m.all)
	}
	return m.status
}

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return tickMsg{} })
}
