package views

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type RestoreCollection struct {
	name         string
	selected     bool
	restorecount int
	totalcount   int
	filePath     string
}

type RestoreDatabase struct {
	name        string
	selected    bool
	collections []RestoreCollection
}

type RetrospectionCompleteMsg []RestoreDatabase

type RestoreSelectionState struct {
	retrospectState  string
	spinner          spinner.Model
	result           []RestoreDatabase
	databaseCursor   int
	collectionCursor int
	columnCursor     int
}

func RestoreSelectionUpdate(pm ProgramModel, msg tea.Msg) (tea.Model, tea.Cmd) {
	pmd := &pm.restoreSelectionState

	switch msg := msg.(type) {
	case RetrospectionCompleteMsg:
		pmd.result = msg
		pmd.retrospectState = "complete"
		pmd.databaseCursor = 0
		pmd.collectionCursor = 0
		pmd.columnCursor = 1
	case tea.KeyPressMsg:
		if pmd.retrospectState == "complete" {
			switch msg.String() {
			case "up":
				if pmd.columnCursor == 1 {
					if pmd.databaseCursor != 0 {
						pmd.databaseCursor--
						pmd.collectionCursor = 0
					}
				}
				if pmd.columnCursor == 2 {
					if pmd.collectionCursor != 0 {
						pmd.collectionCursor--
					}
				}
			case "down":
				if pmd.columnCursor == 1 {
					if pmd.databaseCursor < len(pmd.result)-1 {
						pmd.databaseCursor++
						pmd.collectionCursor = 0
					}
				}
				if pmd.columnCursor == 2 {
					if len(pmd.result) > 0 && pmd.collectionCursor < len(pmd.result[pmd.databaseCursor].collections)-1 {
						pmd.collectionCursor++
					}
				}
			case "space":
				if pmd.columnCursor == 1 && len(pmd.result) > 0 {
					pmd.result[pmd.databaseCursor].selected = !pmd.result[pmd.databaseCursor].selected
					db := &pmd.result[pmd.databaseCursor]
					for adx := range db.collections {
						db.collections[adx].selected = db.selected
					}
				}
				if pmd.columnCursor == 2 && len(pmd.result) > 0 && len(pmd.result[pmd.databaseCursor].collections) > 0 {
					pmd.result[pmd.databaseCursor].collections[pmd.collectionCursor].selected =
						!pmd.result[pmd.databaseCursor].collections[pmd.collectionCursor].selected
					anySelected := slices.ContainsFunc(pmd.result[pmd.databaseCursor].collections, func(c RestoreCollection) bool {
						return c.selected
					})
					pmd.result[pmd.databaseCursor].selected = anySelected
				}
			case "right":
				pmd.columnCursor = 2
			case "left":
				pmd.columnCursor = 1
			case "a":
				restoreSelectAll(&pm, true)
			case "d":
				restoreSelectAll(&pm, false)
			case "enter":
				anySelected := slices.ContainsFunc(pmd.result, func(c RestoreDatabase) bool {
					return c.selected
				})
				if anySelected {
					pm.activeView = "restore-progression"
					pm.restoreProgressionState.viewport.SetContentLines(restoreProgressionRows(pm))
					return pm, tea.Batch(restoreProgressionTicker(), pm.restoreExecute)
				}
			}
		}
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
	if len(pm.restoreSelectionState.result) == 0 {
		return fmt.Sprintf("No backup files found in %s", pm.opsViewState.path)
	}

	leftPaneContent := strings.Builder{}
	rightPaneContent := strings.Builder{}
	leftPaneContent.WriteString("Select Database\n\n")
	rightPaneContent.WriteString("Select Collections\n\n")

	visible := paneItemCapacity(pm)
	dbStart, dbEnd := scrollWindow(pm.restoreSelectionState.databaseCursor, len(pm.restoreSelectionState.result), visible)

	for adx, adv := range pm.restoreSelectionState.result {
		if adx < dbStart || adx >= dbEnd {
			continue
		}
		isSelected := func() string {
			if adv.selected {
				return "[/]"
			} else {
				return "[ ]"
			}
		}()

		if adx == pm.restoreSelectionState.databaseCursor {
			s := fmt.Sprintf("%s %s\n", isSelected, adv.name)
			s = highlightStyle.Render(s)
			s = strings.Trim(s, " ")
			fmt.Fprint(&leftPaneContent, s)

			collStart, collEnd := scrollWindow(pm.restoreSelectionState.collectionCursor, len(adv.collections), visible)
			for bdx := collStart; bdx < collEnd; bdx++ {
				bdv := adv.collections[bdx]
				isSelected := func() string {
					if bdv.selected {
						return "[/]"
					} else {
						return "[ ]"
					}
				}()
				d := fmt.Sprintf("%s %s\n", isSelected, bdv.name)
				if bdx == pm.restoreSelectionState.collectionCursor && pm.restoreSelectionState.columnCursor == 2 {
					d = highlightStyle.Render(d)
					d = strings.Trim(d, " ")
				}
				fmt.Fprint(&rightPaneContent, d)
			}
		} else {
			fmt.Fprintf(&leftPaneContent, "%s %s\n", isSelected, adv.name)
		}
	}

	leftPane := lipgloss.NewStyle().
		Height(pm.height-4).
		Width(int(math.Round(float64(pm.width)*float64(0.4)))).
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1, 0, 1)

	rightPane := lipgloss.NewStyle().
		Height(pm.height-4).
		Width(int(math.Round(float64(pm.width)*float64(0.6)))).
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1, 0, 1)

	switch pm.restoreSelectionState.columnCursor {
	case 1:
		leftPane = leftPane.BorderForeground(lipgloss.Color("#00b8a1"))
	case 2:
		rightPane = rightPane.BorderForeground(lipgloss.Color("#00b8a1"))
	}

	legendString := "\n [left/right] Select Columns    [up/down] Selection    [a/d] Select/Deselect All    [space] Select    [enter] Restore"
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane.Render(leftPaneContent.String()), rightPane.Render(rightPaneContent.String())) +
		legendString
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

		fileNames := make(map[string]bool, len(files))
		for _, file := range files {
			fileNames[file.Name()] = true
		}

		for _, file := range files {
			if file.IsDir() {
				continue
			}
			if strings.ToLower(filepath.Ext(file.Name())) != ".json" {
				continue
			}
			if strings.HasSuffix(strings.ToLower(file.Name()), ".indexes.json") {
				dataFile := file.Name()[:len(file.Name())-len(".indexes.json")] + ".json"
				if fileNames[dataFile] {
					continue
				}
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

func restoreSelectAll(pm *ProgramModel, selection bool) {
	pmd := &pm.restoreSelectionState
	switch pmd.columnCursor {
	case 1:
		for adx := range pmd.result {
			pmd.result[adx].selected = selection
			for bdx := range pmd.result[adx].collections {
				pmd.result[adx].collections[bdx].selected = selection
			}
		}
	case 2:
		if len(pmd.result) == 0 {
			return
		}
		pmd.result[pmd.databaseCursor].selected = selection
		for adx := range pmd.result[pmd.databaseCursor].collections {
			pmd.result[pmd.databaseCursor].collections[adx].selected = selection
		}
	}
}
