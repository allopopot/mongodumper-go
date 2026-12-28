package views

import (
	"fmt"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

type ProgramModel struct {
	activeView              string
	width                   int
	height                  int
	connectionViewState     ConnectionState
	opsViewState            OpsState
	backupSelectionState    BackupSelectionState
	backupProgressionState  BackupProgressionState
	restoreSelectionState   RestoreSelectionState
	restoreProgressionState RestoreProgressionState
}

func (pm ProgramModel) Init() tea.Cmd {
	return nil
}

func (pm ProgramModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return pm, tea.Quit
		}
	case tea.WindowSizeMsg:
		pm.height = msg.Height
		pm.width = msg.Width
		pm.backupProgressionState.viewport.SetWidth(msg.Width)
		pm.backupProgressionState.viewport.SetHeight(msg.Height - 6)
		pm.restoreProgressionState.viewport.SetWidth(msg.Width)
		pm.restoreProgressionState.viewport.SetHeight(msg.Height - 6)
	}

	switch pm.activeView {
	case "conn":
		return ConnectionFormUpdate(pm, msg)
	case "ops":
		return OpsFormUpdate(pm, msg)
	case "backup-selection":
		return BackupSelectionUpdate(pm, msg)
	case "backup-progression":
		return BackupProgressionUpdate(pm, msg)
	case "complete":
		return CompleteUpdate(pm, msg)
	case "restore-selection":
		return RestoreSelectionUpdate(pm, msg)
	case "restore-progression":
		return RestoreProgressionUpdate(pm, msg)
	}

	return pm, nil
}

func (pm ProgramModel) View() tea.View {

	s := RenderAppTitle(pm.width, pm.height)

	switch pm.activeView {
	case "conn":
		s += ConnectionFormView(pm)
	case "ops":
		s += OpsFormView(pm)
	case "backup-selection":
		s += BackupSelectionView(pm)
	case "backup-progression":
		s += BackupProgressionView(pm)
	case "complete":
		s += CompleteView(pm)
	case "restore-selection":
		s += RestoreSelectionView(pm)
	case "restore-progression":
		s += RestoreProgressionView(pm)
	default:
		s += fmt.Sprintf("Active View: %s", pm.activeView)
	}

	v := tea.NewView(s)
	v.AltScreen = true
	return v
}

func IntializeProgram() ProgramModel {
	spn := spinner.New()
	spn.Spinner = spinner.Meter

	return ProgramModel{
		activeView: "conn",
		connectionViewState: ConnectionState{
			init: false,
			form: ConnectionForm,
		},
		opsViewState: OpsState{
			init: false,
			form: OpsForm,
			mode: "",
			path: "./backups",
		},
		backupSelectionState: BackupSelectionState{
			introspectState:  "idle",
			spinner:          spn,
			introspectResult: nil,
			databaseCursor:   0,
			collectionCursor: 0,
			columnCursor:     1,
		},
		backupProgressionState: BackupProgressionState{
			viewport: viewport.New(),
		},
		restoreSelectionState: RestoreSelectionState{
			spinner:          spn,
			retrospectState:  "idle",
			databaseCursor:   0,
			collectionCursor: 0,
			columnCursor:     1,
		},
		restoreProgressionState: RestoreProgressionState{
			viewport: viewport.New(),
		},
	}
}
