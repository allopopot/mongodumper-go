package views

import (
	"fmt"
	"math"
	"mongodumper-go/operations"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type IntrospectionCompleteMsg map[string][]string

type BackupSelectionState struct {
	introspectState  string
	introspectResult IntrospectionCompleteMsg
	spinner          spinner.Model
}

func BackupSelectionUpdate(pm ProgramModel, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case IntrospectionCompleteMsg:
		pm.backupSelectionState.introspectResult = msg
		pm.backupSelectionState.introspectState = "complete"
	}
	sUpdate, cmd := pm.backupSelectionState.spinner.Update(msg)
	pm.backupSelectionState.spinner = sUpdate
	return pm, cmd
}

func BackupSelectionView(pm ProgramModel) string {
	if pm.backupSelectionState.introspectState == "running" {
		return fmt.Sprintf("%s Introspection in progress", pm.backupSelectionState.spinner.View())
	}

	leftPaneContent := strings.Builder{}
	leftPaneContent.WriteString("Select Database\n\n")

	for adx, _ := range pm.backupSelectionState.introspectResult {
		fmt.Fprintf(&leftPaneContent, "- %s\n", adx)
	}

	leftPane := lipgloss.NewStyle().
		Height(pm.height-3).
		Width(int(math.Round(float64(pm.width)*float64(0.4)))).
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1, 0, 1).
		Render(leftPaneContent.String())

	rightPane := lipgloss.NewStyle().
		Height(pm.height-3).
		Width(int(math.Round(float64(pm.width)*float64(0.6)))).
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1, 0, 1).
		Render("Hello World")

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func IntropsectExecute() tea.Msg {
	ax := operations.Introspect()
	return IntrospectionCompleteMsg(ax)
}
