package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ladder/internal/audio"
	"ladder/internal/content"
)

var (
	dim    = lipgloss.NewStyle().Faint(true)
	answer = lipgloss.NewStyle().Bold(true)
	page   = lipgloss.NewStyle().Padding(1, 2)
)

type stage int

const (
	pieces stage = iota
	question
	revealed
)

type Model struct {
	lesson content.Lesson
	player *audio.Player
	step   int
	stage  stage
	width  int
}

func New(lesson content.Lesson, player *audio.Player) Model {
	return Model{lesson: lesson, player: player}.goTo(0)
}

func (m Model) goTo(step int) Model {
	m.step = step
	m.stage = question
	if step < len(m.lesson.Ladder) && len(m.lesson.Ladder[step].New) > 0 {
		m.stage = pieces
	}
	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			if m.stage == revealed {
				m.player.Play(m.step)
			}
		case "enter":
			switch {
			case m.stage != revealed:
				m.stage++
				if m.stage == revealed {
					m.player.Play(m.step)
				}
			case m.step < len(m.lesson.Ladder):
				m.player.Stop()
				m = m.goTo(m.step + 1)
			default:
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

// The step after the last one is the whole story.
func (m Model) View() string {
	var b strings.Builder
	if m.stage == pieces {
		for _, p := range m.lesson.Ladder[m.step].New {
			b.WriteString(p.SR + dim.Render(" — "+p.RU) + "\n")
		}
	} else {
		phrase := m.lesson.Text
		if m.step < len(m.lesson.Ladder) {
			phrase = m.lesson.Ladder[m.step].Phrase
		}
		b.WriteString(phrase.RU + "\n\n")
		if m.stage == revealed {
			b.WriteString(answer.Render(phrase.SR))
		}
	}
	keys := "enter · q"
	if m.stage == revealed && m.player.Has(m.step) {
		keys = "enter · r · q"
	}
	b.WriteString("\n\n" + dim.Render(keys))
	return page.Width(m.width).Render(b.String())
}
