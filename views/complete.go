package views

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func CompleteUpdate(pm ProgramModel, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			return pm, tea.Quit
		}
	}
	return pm, nil
}

func CompleteView(pm ProgramModel) string {
	a := "OPERATION COMPLETE\nPress Enter or q key to exit."
	return lipgloss.NewStyle().
		Width(pm.width).
		Height(pm.height - 3).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#00b8a1")).
		Foreground(lipgloss.Color("#00b8a1")).
		Align(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Render(a)
}
