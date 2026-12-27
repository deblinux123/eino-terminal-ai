package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/deblinux123/eino-terminal-ai/internal/tui"
)

func main() {
	app := tui.New()

	program := tea.NewProgram(app)

	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Application error: %v\n", err)
		os.Exit(1)
	}
}
