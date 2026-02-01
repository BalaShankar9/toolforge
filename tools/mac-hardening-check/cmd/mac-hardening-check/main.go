package main

import (
	"log"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/BalaShankar9/toolforge/tools/mac-hardening-check/internal/app"
)

func main() {
	p := tea.NewProgram(app.New())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
