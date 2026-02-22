package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	tea "github.com/charmbracelet/bubbletea"
)


type Model struct {
	volume		int 
	mute 		bool
	paused		bool
	player 		*Player
}


func (m Model) Init() tea.Cmd{
	return nil 
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case " ":
			m.paused = !m.paused
			m.player.sendCmd("set_property", "pause", m.paused)
		case "m":
			m.mute= !m.mute
			m.player.sendCmd("set_property", "mute", m.mute)
		case "up":
			m.volume = min(100, m.volume+5)
			m.player.sendCmd("set_property", "volume", m.volume)
		case "down":
			m.volume = max(0, m.volume-5)
			m.player.sendCmd("set_property", "volume", m.volume)
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	
	return m, nil
}	


var (
    titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("46"))
    statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true)
    barStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
    dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
    keyStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true)
	labelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

func (m Model) View() string {
    status := statusStyle.Render("▶ PLAYING")
    if m.paused {
        status = statusStyle.Foreground(lipgloss.Color("245")).Render("⏸ PAUSED")
    }
    if m.mute {
        status += dimStyle.Render(" (mute)")
    }

    bar := barStyle.Render(strings.Repeat("█", m.volume/5)) +
        dimStyle.Render(strings.Repeat("░", 20-m.volume/5))

		controls := fmt.Sprintf("%s %s  %s %s  %s %s  %s %s",
		keyStyle.Render("↑/↓"), labelStyle.Render("volume"),
		keyStyle.Render("SPC"), labelStyle.Render("pause"),
		keyStyle.Render("m"), labelStyle.Render("mute"),
		keyStyle.Render("q"), labelStyle.Render("quit"),

	)

	return fmt.Sprintf("\n  %s\n\n  %s %s\n  %s [%s] %s\n\n  %s\n",
	titleStyle.Render("DevOps Radio"),
	labelStyle.Render("Status :"), status,
	labelStyle.Render("Volume :"), bar,
	dimStyle.Render(fmt.Sprintf("%d%%", m.volume)),
	controls,
)
}
