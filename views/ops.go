package views

import (
	"errors"
	"mongodumper-go/dbcontext"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type OpsState struct {
	init bool
	form *huh.Form
	uri  string
	mode string
	path string
}

var OpsForm = huh.NewForm(
	huh.NewGroup(
		huh.NewInput().Title("Enter MongoDB URI Connection").Key("uri").Validate(func(s string) error {
			return nil
		}).Validate(func(s string) error {
			_, err := dbcontext.InitDB(s)
			return err
		}),
		huh.NewSelect[string]().Title("Select Operation Mode").Options(
			huh.NewOption("Backup", "backup"),
			huh.NewOption("Restore", "restore"),
		).Key("mode"),
		huh.NewFilePicker().Title("Select Path").
			DirAllowed(true).
			FileAllowed(false).
			CurrentDirectory(".").
			Key("path").
			Validate(func(s string) error {
				if len(s) == 0 {
					return errors.New("Please select a path.")
				}
				return nil
			}),
	).Title("Setup"),
)

func OpsFormUpdate(pm ProgramModel, msg tea.Msg) (tea.Model, tea.Cmd) {
	if !pm.opsViewState.init {
		pm.opsViewState.init = true
		return pm, pm.opsViewState.form.Init()
	}

	form, cmd := pm.opsViewState.form.Update(msg)

	if f, ok := form.(*huh.Form); ok {
		pm.opsViewState.form = f
	}

	if pm.opsViewState.form.State == huh.StateCompleted {
		pm.opsViewState.uri = pm.opsViewState.form.GetString("uri")
		pm.opsViewState.mode = pm.opsViewState.form.GetString("mode")
		pm.opsViewState.path = pm.opsViewState.form.GetString("path")
		if pm.opsViewState.mode == "backup" {
			pm.activeView = "backup-selection"
			pm.backupSelectionState.introspectState = "running"
			return pm, tea.Batch(IntropsectExecute, pm.backupSelectionState.spinner.Tick)
		}
		if pm.opsViewState.mode == "restore" {
			pm.activeView = "restore-selection"
			pm.restoreSelectionState.retrospectState = "running"
			return pm, tea.Batch(pm.RetrospectExecute, pm.restoreSelectionState.spinner.Tick)
		}
	}

	return pm, cmd
}

func OpsFormView(pm ProgramModel) string {
	return pm.opsViewState.form.View()
}
