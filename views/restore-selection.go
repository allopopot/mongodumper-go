package views

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

type RestoreCollection struct {
	name     string
	selected bool
	filePath string
}

type RestoreDatabase struct {
	name        string
	selected    bool
	collections []RestoreCollection
}

type RetrospectionCompleteMsg []RestoreDatabase

type RestoreSelectionState struct {
	retrospectState string
	spinner         spinner.Model
	result          []RestoreDatabase
}

func RestoreSelectionUpdate(pm ProgramModel, msg tea.Msg) (tea.Model, tea.Cmd) {
	pmd := &pm.restoreSelectionState

	switch msg := msg.(type) {
	case RetrospectionCompleteMsg:
		pmd.result = msg
		pmd.retrospectState = "complete"
	}

	if pmd.retrospectState != "complete" {
		sUpdate, cmd := pmd.spinner.Update(msg)
		pmd.spinner = sUpdate
		return pm, cmd
	}

	return pm, nil
}

func RestoreSelectionView(pm ProgramModel) string {
	if pm.restoreSelectionState.retrospectState == "running" {
		return fmt.Sprintf("%s Retrospection in progress", pm.restoreSelectionState.spinner.View())
	}
	return "Retrospection Complete"
}

func (pm *ProgramModel) RetrospectExecute() tea.Msg {
	root := pm.opsViewState.path

	entries, err := os.ReadDir(root)
	if err != nil {
		return RetrospectionCompleteMsg{}
	}

	var result []RestoreDatabase
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		dbName := entry.Name()
		dbPath := filepath.Join(root, dbName)
		files, err := os.ReadDir(dbPath)
		if err != nil {
			continue
		}

		db := RestoreDatabase{
			name: dbName,
		}

		for _, file := range files {
			if file.IsDir() {
				continue
			}
			if strings.ToLower(filepath.Ext(file.Name())) != ".json" {
				continue
			}

			collectionName := strings.TrimSuffix(file.Name(), filepath.Ext(file.Name()))
			db.collections = append(db.collections, RestoreCollection{
				name:     collectionName,
				filePath: filepath.Join(dbPath, file.Name()),
			})
		}

		result = append(result, db)
	}

	return RetrospectionCompleteMsg(result)
}
