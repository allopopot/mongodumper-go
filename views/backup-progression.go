package views

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	backupColumnDBWidth    = 30
	backupColumnCountWidth = 25
	backupColumnGap        = 2
)

type BackupProgressionState struct {
	viewport viewport.Model
}

func BackupProgressionUpdate(pm ProgramModel, msg tea.Msg) (tea.Model, tea.Cmd) {
	pm.backupProgressionState.viewport.SetContentLines(backupProgressionRows(pm))

	var cmd tea.Cmd
	pm.backupProgressionState.viewport, cmd = pm.backupProgressionState.viewport.Update(msg)
	return pm, cmd
}

func BackupProgressionView(pm ProgramModel) string {
	return lipgloss.JoinVertical(
		lipgloss.Left,
		backupProgressionHeader(pm),
		pm.backupProgressionState.viewport.View(),
	)
}

func backupProgressionHeader(pm ProgramModel) string {
	header := backupProgressionLine(pm, "DB/Col", "Backup/Total Count", "Progress")
	return lipgloss.NewStyle().
		Bold(true).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(lipgloss.Color("240")).
		Render(header)
}

func backupProgressionRows(pm ProgramModel) []string {
	pmd := &pm.backupSelectionState.introspectResult

	rws := []string{}
	for _, adv := range *pmd {
		if adv.selected {
			rws = append(rws, backupProgressionLine(
				pm,
				fmt.Sprintf("• %s", adv.database),
				fmt.Sprintf("%d/%d", adv.backupcount, adv.totalcount),
				backupProgressionBar(pm, 0.3),
			))
			for _, bdv := range adv.collections {
				if bdv.selected {
					rws = append(rws, backupProgressionLine(
						pm,
						fmt.Sprintf("  – %s", bdv.name),
						fmt.Sprintf("%d/%d", bdv.backupcount, bdv.totalcount),
						backupProgressionBar(pm, 0.6),
					))
				}
			}
			rws = append(rws, strings.Repeat("—", pm.width))
		}
	}
	return rws
}

func backupProgressionLine(pm ProgramModel, dbCol, countCol, progressCol string) string {
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		backupProgressionCell(dbCol, backupColumnDBWidth),
		strings.Repeat(" ", backupColumnGap),
		backupProgressionCell(countCol, backupColumnCountWidth),
		strings.Repeat(" ", backupColumnGap),
		backupProgressionCell(progressCol, backupProgressColumnWidth(pm)),
	)
}

func backupProgressionCell(value string, width int) string {
	return lipgloss.NewStyle().
		Width(width).
		MaxWidth(width).
		Inline(true).
		Render(value)
}

func backupProgressionBar(pm ProgramModel, percent float64) string {
	prg := progress.New()
	prg.SetWidth(backupProgressBarWidth(pm))
	return prg.ViewAs(percent)
}

func backupProgressColumnWidth(pm ProgramModel) int {
	return max(0, pm.width-backupColumnDBWidth-backupColumnCountWidth-2*backupColumnGap)
}

func backupProgressBarWidth(pm ProgramModel) int {
	return max(0, backupProgressColumnWidth(pm)-2)
}
