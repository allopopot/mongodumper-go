package views

import (
	"fmt"
	"math"
	"mongodumper-go/operations"
	"slices"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type IntrospectionCompleteMsg []IntrospectResult

type IntrospectResult struct {
	database    string
	selected    bool
	collections []IntrospectResultCollections
}

type IntrospectResultCollections struct {
	name        string
	selected    bool
	backupcount int
	totalcount  int
}

type BackupSelectionState struct {
	introspectState  string
	introspectResult IntrospectionCompleteMsg
	spinner          spinner.Model
	databaseCursor   int
	collectionCursor int
	columnCursor     int
}

func BackupSelectionUpdate(pm ProgramModel, msg tea.Msg) (tea.Model, tea.Cmd) {
	pmd := &pm.backupSelectionState
	switch msg := msg.(type) {
	case IntrospectionCompleteMsg:
		pmd.introspectResult = msg
		pmd.introspectState = "complete"
	case tea.KeyPressMsg:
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
				if pmd.databaseCursor < len(pmd.introspectResult)-1 {
					pmd.databaseCursor++
					pmd.collectionCursor = 0
				}
			}
			if pmd.columnCursor == 2 {
				if pmd.collectionCursor < len(pmd.introspectResult[pmd.databaseCursor].collections)-1 {
					pmd.collectionCursor++
				}
			}
		case "space":
			if pmd.columnCursor == 1 {
				pmd.introspectResult[pmd.databaseCursor].selected = !pmd.introspectResult[pmd.databaseCursor].selected
				db := &pmd.introspectResult[pmd.databaseCursor]
				for adx := range db.collections {
					db.collections[adx].selected = db.selected
				}
			}
			if pmd.columnCursor == 2 {
				pmd.introspectResult[pmd.databaseCursor].collections[pmd.collectionCursor].selected =
					!pmd.introspectResult[pmd.databaseCursor].collections[pmd.collectionCursor].selected
				anySelected := slices.ContainsFunc(pmd.introspectResult[pmd.databaseCursor].collections, func(c IntrospectResultCollections) bool {
					return c.selected
				})
				pmd.introspectResult[pmd.databaseCursor].selected = anySelected
			}
		case "right":
			pmd.columnCursor = 2
		case "left":
			pmd.columnCursor = 1
		case "a":
			SelectAll(&pm, true)
		case "d":
			SelectAll(&pm, false)
		case "enter":
			anySelected := slices.ContainsFunc(pmd.introspectResult, func(c IntrospectResult) bool {
				return c.selected
			})
			if anySelected {
				pm.activeView = "backup-progression"
				pm.backupProgressionState.viewport.SetContentLines(backupProgressionRows(pm))
				return pm, tea.Batch(backupProgressionTicker(), pm.backupExecute)
			}
		}
	}

	if pmd.introspectState != "complete" {
		sUpdate, cmd := pmd.spinner.Update(msg)
		pmd.spinner = sUpdate
		return pm, cmd
	}

	return pm, nil
}

func BackupSelectionView(pm ProgramModel) string {
	if pm.backupSelectionState.introspectState == "running" {
		return fmt.Sprintf("%s Introspection in progress", pm.backupSelectionState.spinner.View())
	}

	leftPaneContent := strings.Builder{}
	rightPaneContent := strings.Builder{}
	leftPaneContent.WriteString("Select Database\n\n")
	rightPaneContent.WriteString("Select Collections\n\n")

	visible := paneItemCapacity(pm)
	dbStart, dbEnd := scrollWindow(pm.backupSelectionState.databaseCursor, len(pm.backupSelectionState.introspectResult), visible)

	for adx, adv := range pm.backupSelectionState.introspectResult {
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

		if adx == pm.backupSelectionState.databaseCursor {
			s := fmt.Sprintf("%s %s\n", isSelected, adv.database)
			s = highlightStyle.Render(s)
			s = strings.Trim(s, " ")
			fmt.Fprint(&leftPaneContent, s)

			collStart, collEnd := scrollWindow(pm.backupSelectionState.collectionCursor, len(adv.collections), visible)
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
				if bdx == pm.backupSelectionState.collectionCursor && pm.backupSelectionState.columnCursor == 2 {
					d = highlightStyle.Render(d)
					d = strings.Trim(d, " ")
				}
				fmt.Fprint(&rightPaneContent, d)
			}
		} else {
			fmt.Fprintf(&leftPaneContent, "%s %s\n", isSelected, adv.database)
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

	switch pm.backupSelectionState.columnCursor {
	case 1:
		leftPane = leftPane.BorderForeground(lipgloss.Color("#00b8a1"))
	case 2:
		rightPane = rightPane.BorderForeground(lipgloss.Color("#00b8a1"))
	}

	legendString := "\n [left/right] Select Columns    [up/down] Selection    [a/d] Select/Deselect All    [space] Select"
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane.Render(leftPaneContent.String()), rightPane.Render(rightPaneContent.String())) +
		legendString
}

func IntropsectExecute() tea.Msg {
	ax := operations.Introspect()

	var bx []IntrospectResult

	for adx, adv := range ax {
		cx := IntrospectResult{
			database: adx,
			selected: false,
		}

		for _, bdv := range adv {
			cx.collections = append(cx.collections, IntrospectResultCollections{
				name:     bdv,
				selected: false,
			})
		}

		bx = append(bx, cx)
	}

	return IntrospectionCompleteMsg(bx)
}

func SelectAll(pm *ProgramModel, selection bool) {
	pmd := &pm.backupSelectionState
	switch pmd.columnCursor {
	case 1:
		for adx, _ := range pmd.introspectResult {
			pmd.introspectResult[adx].selected = selection
			for bdx, _ := range pmd.introspectResult[adx].collections {
				pmd.introspectResult[adx].collections[bdx].selected = selection
			}
		}
	case 2:
		pmd.introspectResult[pmd.databaseCursor].selected = selection
		for adx, _ := range pmd.introspectResult[pmd.databaseCursor].collections {
			pmd.introspectResult[pmd.databaseCursor].collections[adx].selected = selection
		}
	}
}
