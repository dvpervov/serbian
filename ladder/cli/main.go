package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"ladder/internal/audio"
	"ladder/internal/content"
	"ladder/internal/ui"
)

func main() {
	if len(os.Args) != 2 {
		fatal(fmt.Errorf("usage: ladder <lesson.json>"))
	}
	lesson, err := content.Load(os.Args[1])
	if err != nil {
		fatal(err)
	}
	player := audio.ForLesson(os.Args[1])
	defer player.Stop()
	if _, err := tea.NewProgram(ui.New(lesson, player), tea.WithAltScreen()).Run(); err != nil {
		fatal(fmt.Errorf("run terminal UI: %w", err))
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "ladder: %v\n", err)
	os.Exit(1)
}
