package tui

import (
	"errors"
	"strings"
	"testing"

	"dockyard/configs"
	"dockyard/internal/docker"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNavigationAndActions(t *testing.T) {
	m := New(nil, configs.Load())
	m = m.apply(containersMsg{items: []docker.Container{
		{ID: "aaaa1111bbbb", Names: "web", Image: "nginx:latest", State: "running"},
	}}).(Model)
	m = m.apply(imagesMsg{items: []docker.Image{
		{ID: "cccc2222dddd", RepoTag: "nginx:latest", Size: "40 MiB"},
	}}).(Model)
	m = m.apply(volumesMsg{items: []docker.Volume{
		{Name: "data", Driver: "local", Scope: "local", Size: "1 MiB"},
	}}).(Model)
	m = m.apply(networksMsg{items: []docker.Network{
		{ID: "eeee3333ffff", Name: "bridge", Driver: "bridge", Scope: "local"},
	}}).(Model)
	m = m.apply(systemMsg{body: "Docker\n  Version: 29.10.2\n"}).(Model)

	if got := m.selectedID(); got != "aaaa1111bbbb" {
		t.Fatalf("selectedID=%q", got)
	}
	m = m.apply(tea.KeyMsg{Type: tea.KeyTab}).(Model)
	if m.page != imagesPage || m.selectedID() != "cccc2222dddd" {
		t.Fatalf("images page failed: page=%v id=%q", m.page, m.selectedID())
	}
	m = m.apply(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")}).(Model)
	if m.page != volumesPage || m.selectedID() != "data" {
		t.Fatalf("volumes page failed: page=%v id=%q", m.page, m.selectedID())
	}
	m = m.apply(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("4")}).(Model)
	if m.page != networksPage || m.selectedID() != "eeee3333ffff" {
		t.Fatalf("networks page failed: page=%v id=%q", m.page, m.selectedID())
	}
	m = m.apply(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")}).(Model)
	if m.pending == nil {
		t.Fatal("pending nil")
	}
	m = m.apply(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")}).(Model)
	if m.pending != nil {
		t.Fatal("pending still set")
	}
	m = m.apply(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("5")}).(Model)
	if m.page != systemPage {
		t.Fatalf("system page failed: page=%v", m.page)
	}
	if got := m.View(); !strings.Contains(got, "^X") || !strings.Contains(got, "Atualizar") {
		t.Fatal("shortcut bar missing")
	}
}

func TestFilterExit(t *testing.T) {
	m := New(nil, configs.Load())
	m = m.apply(tea.KeyMsg{Type: tea.KeyCtrlW}).(Model)
	if !m.filtering {
		t.Fatal("filter not active")
	}
	m = m.apply(tea.KeyMsg{Type: tea.KeyEsc}).(Model)
	if m.filtering {
		t.Fatal("esc did not exit filter")
	}
	m = m.apply(tea.KeyMsg{Type: tea.KeyCtrlW}).(Model)
	if !m.filtering {
		t.Fatal("ctrl+w did not reopen filter")
	}
	m = m.apply(tea.KeyMsg{Type: tea.KeyEnter}).(Model)
	if m.filtering {
		t.Fatal("enter did not exit filter")
	}
}

func TestErrorWaitsForKey(t *testing.T) {
	m := New(nil, configs.Load())
	m = m.apply(containersMsg{items: []docker.Container{
		{ID: "aaaa1111bbbb", Names: "web"},
	}}).(Model)
	m = m.apply(errMsg{err: errors.New("daemon offline")}).(Model)
	if !m.errOpen || !strings.Contains(m.View(), "daemon offline") {
		t.Fatal("error banner missing")
	}
	m = m.apply(containersMsg{items: []docker.Container{
		{ID: "aaaa1111bbbb", Names: "web"},
	}}).(Model)
	if !m.errOpen || !strings.Contains(m.View(), "daemon offline") {
		t.Fatal("error vanished before keypress")
	}
	m = m.apply(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")}).(Model)
	if m.errOpen || strings.Contains(m.View(), "daemon offline") {
		t.Fatal("error stayed after keypress")
	}
	if !strings.Contains(m.View(), "web") {
		t.Fatal("list disappeared")
	}
}

func (m Model) apply(msg tea.Msg) tea.Model {
	next, _ := m.Update(msg)
	return next
}
