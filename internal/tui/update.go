package tui

import (
	"context"
	"strconv"
	"time"

	"dockyard/internal/docker"
	"dockyard/internal/system"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
		return m, nil

	case containersMsg:
		m.containers = msg.items
		if m.page == containersPage && !m.statusSticky {
			m.status = "containers: " + strconv.Itoa(len(m.containers))
		}
		m.syncRows()
		return m, nil

	case imagesMsg:
		m.images = msg.items
		if m.page == imagesPage && !m.statusSticky {
			m.status = "images: " + strconv.Itoa(len(m.images))
		}
		m.syncRows()
		return m, nil

	case volumesMsg:
		m.volumes = msg.items
		if m.page == volumesPage && !m.statusSticky {
			m.status = "volumes: " + strconv.Itoa(len(m.volumes))
		}
		m.syncRows()
		return m, nil

	case networksMsg:
		m.networks = msg.items
		if m.page == networksPage && !m.statusSticky {
			m.status = "networks: " + strconv.Itoa(len(m.networks))
		}
		m.syncRows()
		return m, nil

	case systemMsg:
		m.system = msg.body
		if m.page == systemPage {
			m.viewport.SetContent(msg.body)
			m.viewport.GotoTop()
			m.status = "system"
		}
		return m, nil

	case detailMsg:
		m.detailTitle = msg.title
		m.viewport.SetContent(msg.body)
		m.viewport.GotoTop()
		m.screen = detailScreen
		m.table.Blur()
		m.status = msg.title
		return m, nil

	case doneMsg:
		m.status = msg.message
		m.statusSticky = true
		return m, m.reload()

	case errMsg:
		m.err = msg.err
		m.errOpen = true
		m.resize()
		return m, nil

	case tickMsg:
		m.statusSticky = false
		if m.errOpen {
			return m, tickCmd(m.cfg.RefreshInterval)
		}
		if m.screen == listScreen && !m.filtering && m.pending == nil {
			return m, tea.Batch(m.reload(), tickCmd(m.cfg.RefreshInterval))
		}
		return m, tickCmd(m.cfg.RefreshInterval)
	}

	if m.errOpen {
		if _, ok := msg.(tea.KeyMsg); ok {
			m.errOpen = false
			m.err = nil
			m.resize()
		}
		return m, nil
	}

	if m.pending != nil {
		if msg, ok := msg.(tea.KeyMsg); ok {
			switch msg.String() {
			case "y", "Y":
				p := m.pending
				m.pending = nil
				return m, runPending(m.svc, p)
			case "n", "N", "esc", "q", "ctrl+c", "ctrl+x":
				m.pending = nil
				m.status = "cancelado"
				return m, nil
			}
		}
		return m, nil
	}

	if m.filtering {
		if msg, ok := msg.(tea.KeyMsg); ok {
			switch msg.String() {
			case "esc", "enter", "ctrl+w":
				return m.stopFilter()
			}
		}
		var cmd tea.Cmd
		m.filter, cmd = m.filter.Update(msg)
		m.syncRows()
		return m, cmd
	}

	if m.screen == detailScreen {
		if msg, ok := msg.(tea.KeyMsg); ok {
			switch msg.String() {
			case "esc", "q", "ctrl+x", "backspace":
				m.screen = listScreen
				m.table.Focus()
				return m, nil
			case "g", "home":
				m.viewport.GotoTop()
			case "G", "end":
				m.viewport.GotoBottom()
			case "ctrl+d":
				m.viewport.HalfPageDown()
			case "ctrl+u":
				m.viewport.HalfPageUp()
			}
		}
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd
	}

	if m.page == systemPage {
		if msg, ok := msg.(tea.KeyMsg); ok {
			switch msg.String() {
			case "ctrl+x", "q":
				return m, tea.Quit
			case "ctrl+r", "R":
				return m, m.reload()
			case "tab":
				return m.switchPage(nextPage(m.page))
			case "1", "2", "3", "4":
				return m.switchPage(pageFromKey(msg.String()))
			case "g", "home":
				m.viewport.GotoTop()
			case "G", "end":
				m.viewport.GotoBottom()
			}
		}
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd
	}

	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "ctrl+x", "q":
			return m, tea.Quit
		case "ctrl+r", "R":
			return m, m.reload()
		case "ctrl+w", "/":
			m.filtering = true
			m.table.Blur()
			m.resize()
			return m, m.filter.Focus()
		case "tab":
			return m.switchPage(nextPage(m.page))
		case "1", "2", "3", "4", "5":
			return m.switchPage(pageFromKey(msg.String()))
		case "a":
			m.all = !m.all
			m.status = "mostrar todos os containers: " + strconv.FormatBool(m.all)
			return m, m.loadContainers()
		case "ctrl+o", "enter":
			return m, m.inspectSelected()
		case "ctrl+l", "l":
			if m.page == containersPage {
				return m, m.logsSelected()
			}
			return m, nil
		case "ctrl+s", "s":
			if m.page == containersPage {
				return m, m.toggleSelected()
			}
			return m, nil
		case "r":
			if m.page == containersPage {
				return m, m.restartSelected()
			}
			return m, nil
		case "d":
			m.setPending()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m Model) stopFilter() (Model, tea.Cmd) {
	m.filtering = false
	m.filter.Blur()
	m.table.Focus()
	m.resize()
	m.syncRows()
	return m, nil
}

func (m Model) switchPage(next page) (Model, tea.Cmd) {
	if m.filtering {
		m.filtering = false
		m.filter.Blur()
		m.filter.Reset()
	}
	m.page = next
	m.screen = listScreen
	m.statusSticky = false
	m.resize()
	if next == systemPage {
		m.table.Blur()
		m.viewport.SetContent(m.system)
		m.viewport.GotoTop()
		m.status = "system"
		return m, m.loadSystem()
	}
	m.setColumns()
	m.table.Focus()
	m.syncRows()
	switch next {
	case containersPage:
		return m, m.loadContainers()
	case imagesPage:
		return m, m.loadImages()
	case volumesPage:
		return m, m.loadVolumes()
	case networksPage:
		return m, m.loadNetworks()
	}
	return m, nil
}

func nextPage(current page) page {
	if current >= systemPage {
		return containersPage
	}
	return current + 1
}

func pageFromKey(k string) page {
	switch k {
	case "2":
		return imagesPage
	case "3":
		return volumesPage
	case "4":
		return networksPage
	case "5":
		return systemPage
	default:
		return containersPage
	}
}

func (m Model) loadContainers() tea.Cmd {
	all := m.all
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		items, err := m.svc.Containers(ctx, all)
		if err != nil {
			return errMsg{err}
		}
		return containersMsg{items}
	}
}

func (m Model) loadImages() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		items, err := m.svc.Images(ctx)
		if err != nil {
			return errMsg{err}
		}
		return imagesMsg{items}
	}
}

func (m Model) loadVolumes() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		items, err := m.svc.Volumes(ctx)
		if err != nil {
			return errMsg{err}
		}
		return volumesMsg{items}
	}
}

func (m Model) loadNetworks() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		items, err := m.svc.Networks(ctx)
		if err != nil {
			return errMsg{err}
		}
		return networksMsg{items}
	}
}

func (m Model) loadSystem() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		info, err := m.svc.Info(ctx)
		if err != nil {
			return errMsg{err}
		}
		usage, err := m.svc.DiskUsage(ctx)
		if err != nil {
			return errMsg{err}
		}
		return systemMsg{body: system.Format(system.Collect(info, usage))}
	}
}

func (m Model) inspectSelected() tea.Cmd {
	id := m.selectedID()
	if id == "" {
		return nil
	}
	svc := m.svc
	p := m.page
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var (
			body string
			err  error
		)
		switch p {
		case containersPage:
			body, err = svc.InspectContainer(ctx, id)
		case imagesPage:
			body, err = svc.InspectImage(ctx, id)
		case volumesPage:
			body, err = svc.InspectVolume(ctx, id)
		case networksPage:
			body, err = svc.InspectNetwork(ctx, id)
		}
		if err != nil {
			return errMsg{err}
		}
		return detailMsg{title: "inspect " + id, body: body}
	}
}

func (m Model) logsSelected() tea.Cmd {
	id := m.selectedID()
	if id == "" || m.page != containersPage {
		return nil
	}
	svc := m.svc
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		body, err := svc.ContainerLogs(ctx, id, "200")
		if err != nil {
			return errMsg{err}
		}
		if body == "" {
			body = "(sem logs)"
		}
		return detailMsg{title: "logs " + id, body: body}
	}
}

func (m Model) toggleSelected() tea.Cmd {
	id, state := m.selectedContainer()
	if id == "" {
		return nil
	}
	svc := m.svc
	start := state != "running"
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var err error
		if start {
			err = svc.StartContainer(ctx, id)
		} else {
			err = svc.StopContainer(ctx, id)
		}
		if err != nil {
			return errMsg{err}
		}
		if start {
			return doneMsg{message: "iniciado " + id}
		}
		return doneMsg{message: "parado " + id}
	}
}

func (m Model) restartSelected() tea.Cmd {
	id := m.selectedID()
	if id == "" || m.page != containersPage {
		return nil
	}
	svc := m.svc
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := svc.RestartContainer(ctx, id); err != nil {
			return errMsg{err}
		}
		return doneMsg{message: "reiniciado " + id}
	}
}

func (m *Model) setPending() {
	id := m.selectedID()
	if id == "" {
		return
	}
	svc := m.svc
	switch m.page {
	case containersPage:
		m.pending = &pending{
			title:   "Remover container " + id + "?",
			confirm: "O container sera forcado a parar e removido.",
			success: "container removido " + id,
			run:     func(ctx context.Context) error { return svc.RemoveContainer(ctx, id) },
		}
	case imagesPage:
		m.pending = &pending{
			title:   "Remover imagem " + id + "?",
			confirm: "A imagem sera removida com force.",
			success: "imagem removida " + id,
			run:     func(ctx context.Context) error { return svc.RemoveImage(ctx, id) },
		}
	case volumesPage:
		m.pending = &pending{
			title:   "Remover volume " + id + "?",
			confirm: "O volume sera removido com force.",
			success: "volume removido " + id,
			run:     func(ctx context.Context) error { return svc.RemoveVolume(ctx, id) },
		}
	case networksPage:
		m.pending = &pending{
			title:   "Remover rede " + id + "?",
			confirm: "A rede sera removida.",
			success: "rede removida " + id,
			run:     func(ctx context.Context) error { return svc.RemoveNetwork(ctx, id) },
		}
	}
}

func runPending(svc *docker.Service, p *pending) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := p.run(ctx); err != nil {
			return errMsg{err}
		}
		return doneMsg{message: p.success}
	}
}
