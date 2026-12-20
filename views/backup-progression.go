package views

import (
	"fmt"
	"mongodumper-go/operations"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var wg sync.WaitGroup

const (
	backupColumnDBWidth    = 30
	backupColumnCountWidth = 25
	backupColumnGap        = 2
)

type tickMsg time.Time
type backupCompleteMsg struct{}

type BackupProgressionState struct {
	viewport   viewport.Model
	isComplete bool
}

func BackupProgressionUpdate(pm ProgramModel, msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd []tea.Cmd
	var cmdx tea.Cmd
	switch msg.(type) {
	case tickMsg:
		cmd = append(cmd, backupProgressionTicker())
	case backupCompleteMsg:
		pm.backupProgressionState.isComplete = true
	}
	pm.backupProgressionState.viewport.SetContentLines(backupProgressionRows(pm))
	pm.backupProgressionState.viewport, cmdx = pm.backupProgressionState.viewport.Update(msg)
	if cmdx != nil {
		cmd = append(cmd, cmdx)
	}
	return pm, tea.Batch(cmd...)
}

func BackupProgressionView(pm ProgramModel) string {
	a := ""
	if pm.backupProgressionState.isComplete {
		c := "//// BACKUP COMPLETE ////"
		b := strings.Repeat("/", pm.width)
		a = fmt.Sprintf("%s%s\n", c, b)
	}
	return lipgloss.JoinVertical(
		lipgloss.Left,
		a,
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
			dbBackup := 0
			dbTotal := 0
			for _, bdv := range adv.collections {
				if bdv.selected {
					dbBackup += bdv.backupcount
					dbTotal += bdv.totalcount
				}
			}
			dbPercent := 0.0
			if dbTotal > 0 {
				dbPercent = float64(dbBackup) / float64(dbTotal)
			}
			rws = append(rws, backupProgressionLine(
				pm,
				fmt.Sprintf("• %s", adv.database),
				fmt.Sprintf("%d/%d", dbBackup, dbTotal),
				backupProgressionBar(pm, dbPercent),
			))
			for _, bdv := range adv.collections {

				if bdv.selected {
					a := 0.0
					if bdv.totalcount > 0 {
						a = float64(bdv.backupcount) / float64(bdv.totalcount)
					}

					var b string
					if bdv.backupcount == bdv.totalcount {
						b = fmt.Sprintf("(%d) done", bdv.backupcount)
					} else {
						b = fmt.Sprintf("%d/%d", bdv.backupcount, bdv.totalcount)
					}

					rws = append(rws, backupProgressionLine(
						pm,
						fmt.Sprintf("  – %s", bdv.name),
						b,
						backupProgressionBar(pm, a),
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
	prg := progress.New(
		progress.WithScaled(false),
		progress.WithColors(lipgloss.Color("#6df7c0"), lipgloss.Color("#26d39a")),
	)
	prg.SetWidth(backupProgressBarWidth(pm))
	return prg.ViewAs(percent)
}

func backupProgressColumnWidth(pm ProgramModel) int {
	return max(0, pm.width-backupColumnDBWidth-backupColumnCountWidth-2*backupColumnGap)
}

func backupProgressBarWidth(pm ProgramModel) int {
	return max(0, backupProgressColumnWidth(pm)-2)
}

func backupProgressionTicker() tea.Cmd {
	return tea.Tick(time.Second*1, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (pm *ProgramModel) backupExecute() tea.Msg {
	a := &pm.backupSelectionState.introspectResult
	for adx, adv := range *a {
		if adv.selected {
			for bdx, bdv := range adv.collections {
				if bdv.selected {
					wg.Go(func() {
						operations.BackupCollection(adv.database, bdv.name, pm.opsViewState.path, func(bc, tc int) {
							pm.backupSelectionState.introspectResult[adx].collections[bdx].backupcount = bc
							pm.backupSelectionState.introspectResult[adx].collections[bdx].totalcount = tc
						})
					})
				}
			}
		}
	}
	wg.Wait()
	return backupCompleteMsg{}
}
