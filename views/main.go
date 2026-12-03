package views

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type ProgramModel struct {
	activeView          string
	connectionViewState ConnectionState
	opsViewState        OpsState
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
	}

	switch pm.activeView {
	case "conn":
		return ConnectionFormUpdate(pm, msg)
	case "ops":
		return OpsFormUpdate(pm, msg)
	}

	return pm, nil
}

func (pm ProgramModel) View() tea.View {

	s := "// MongoDumper //"
	s += strings.Repeat("/", 100)
	s += "\n\n"

	switch pm.activeView {
	case "conn":
		s += ConnectionFormView(pm)
	case "ops":
		s += OpsFormView(pm)
	default:
		s += fmt.Sprintf("Active View: %s", pm.activeView)
	}

	v := tea.NewView(s)
	v.AltScreen = true
	return v
}

func IntializeProgram() ProgramModel {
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
		},
	}
}
