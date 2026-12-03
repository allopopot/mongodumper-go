package views

import (
	"fmt"
	"mongodumper-go/operations"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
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
	return fmt.Sprintf("introspectResult: %s", pm.backupSelectionState.introspectResult)
}

func IntropsectExecute() tea.Msg {
	time.Sleep(time.Second * 1)
	ax := operations.Introspect()
	return IntrospectionCompleteMsg(ax)
}
