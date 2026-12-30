package main

import (
	"context"
	"flag"
	"log"

	"github.com/CBYeuler/automation-backend/tui/internal/api"
	"github.com/CBYeuler/automation-backend/tui/internal/theme"
	"github.com/CBYeuler/automation-backend/tui/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	base := flag.String("server", "http://localhost:8080", "automation API base URL")
	flag.Parse()
	client, err := api.New(*base)
	if err != nil {
		log.Fatal(err)
	}
	path, err := theme.Path()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	model := ui.New(ctx, client, path)
	_, err = tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	if err != nil {
		cancel()
		log.Fatal(err)
	}
}
