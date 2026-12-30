package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"dockyard/configs"
	"dockyard/internal/docker"
	"dockyard/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	cfg := configs.Load()

	svc, err := docker.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro ao criar cliente Docker:", err)
		os.Exit(1)
	}
	defer svc.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	err = svc.Ping(ctx)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Docker inacessivel:", err)
		fmt.Fprintln(os.Stderr, "verifique o daemon e DOCKER_HOST (padrao: unix:///var/run/docker.sock)")
		os.Exit(1)
	}

	p := tea.NewProgram(tui.New(svc, cfg), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "erro na TUI:", err)
		os.Exit(1)
	}
}
