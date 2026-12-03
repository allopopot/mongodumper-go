package views

import (
	"mongodumper-go/dbcontext"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type ConnectionState struct {
	init bool
	form *huh.Form
}

var ConnectionForm = huh.NewForm(
	huh.NewGroup(
		huh.NewInput().Title("Enter MongoDB URI Connection").Validate(func(s string) error {
			return nil
		}).Validate(func(s string) error {
			_, err := dbcontext.InitDB(s)
			return err
		}),
	).Title("Database Connection"),
)

func ConnectionFormUpdate(pm ProgramModel, msg tea.Msg) (tea.Model, tea.Cmd) {

	if !pm.connectionViewState.init {
		pm.connectionViewState.init = true
		return pm, pm.connectionViewState.form.Init()
	}

	form, cmd := pm.connectionViewState.form.Update(msg)

	if f, ok := form.(*huh.Form); ok {
		pm.connectionViewState.form = f
	}

	if pm.connectionViewState.form.State == huh.StateCompleted {
		pm.activeView = "ops"
		cmd = OpsForm.Init()
	}

	return pm, cmd
}

func ConnectionFormView(pm ProgramModel) string {
	return pm.connectionViewState.form.View()
}
