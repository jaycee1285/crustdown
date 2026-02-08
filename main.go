package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"crustdown/internal/app"
)

func main() {
	var initialFile string
	if len(os.Args) > 1 {
		initialFile = strings.Join(os.Args[1:], " ")
	}

	m := app.New(initialFile)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
