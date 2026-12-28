package views

import (
	"fmt"
	"mongodumper-go/operations"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	restoreColumnDBWidth    = 30
	restoreColumnCountWidth = 25
	restoreColumnGap        = 2
)

type restoreCompleteMsg struct{}

type RestoreProgressionState struct {
	viewport viewport.Model
}

func RestoreProgressionUpdate(pm ProgramModel, msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd []tea.Cmd
	var cmdx tea.Cmd
	switch msg.(type) {
	case tickMsg:
		cmd = append(cmd, restoreProgressionTicker())
	case restoreCompleteMsg:
		pm.activeView = "complete"
	}
	pm.restoreProgressionState.viewport.SetContentLines(restoreProgressionRows(pm))
	pm.restoreProgressionState.viewport, cmdx = pm.restoreProgressionState.viewport.Update(msg)
	if cmdx != nil {
		cmd = append(cmd, cmdx)
	}
	return pm, tea.Batch(cmd...)
}

func RestoreProgressionView(pm ProgramModel) string {
	return lipgloss.JoinVertical(
		lipgloss.Left,
		restoreProgressionHeader(pm),
		pm.restoreProgressionState.viewport.View(),
	)
}

func restoreProgressionHeader(pm ProgramModel) string {
	header := restoreProgressionLine(pm, "DB/Col", "Restore/Total Count", "Progress")
	return lipgloss.NewStyle().
		Bold(true).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(lipgloss.Color("240")).
		Render(header)
}

func restoreProgressionRows(pm ProgramModel) []string {
	pmd := &pm.restoreSelectionState.result

	rws := []string{}
	for _, adv := range *pmd {
		if adv.selected {
			dbRestore := 0
			dbTotal := 0
			for _, bdv := range adv.collections {
				if bdv.selected {
					dbRestore += bdv.restorecount
					dbTotal += bdv.totalcount
				}
			}
			dbPercent := 0.0
			if dbTotal > 0 {
				dbPercent = float64(dbRestore) / float64(dbTotal)
			}
			rws = append(rws, restoreProgressionLine(
				pm,
				fmt.Sprintf("• %s", adv.name),
				fmt.Sprintf("%d/%d", dbRestore, dbTotal),
				restoreProgressionBar(pm, dbPercent),
			))
			for _, bdv := range adv.collections {

				if bdv.selected {
					a := 0.0
					if bdv.totalcount > 0 {
						a = float64(bdv.restorecount) / float64(bdv.totalcount)
					}

					var b string
					if bdv.restorecount == bdv.totalcount {
						b = fmt.Sprintf("(%d) done", bdv.restorecount)
					} else {
						b = fmt.Sprintf("%d/%d", bdv.restorecount, bdv.totalcount)
					}

					rws = append(rws, restoreProgressionLine(
						pm,
						fmt.Sprintf("  – %s", bdv.name),
						b,
						restoreProgressionBar(pm, a),
					))
				}
			}
			rws = append(rws, strings.Repeat("—", pm.width))
		}
	}
	return rws
}

func restoreProgressionLine(pm ProgramModel, dbCol, countCol, progressCol string) string {
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		restoreProgressionCell(dbCol, restoreColumnDBWidth),
		strings.Repeat(" ", restoreColumnGap),
		restoreProgressionCell(countCol, restoreColumnCountWidth),
		strings.Repeat(" ", restoreColumnGap),
		restoreProgressionCell(progressCol, restoreProgressColumnWidth(pm)),
	)
}

func restoreProgressionCell(value string, width int) string {
	return lipgloss.NewStyle().
		Width(width).
		MaxWidth(width).
		Inline(true).
		Render(value)
}

func restoreProgressionBar(pm ProgramModel, percent float64) string {
	prg := progress.New(
		progress.WithScaled(false),
		progress.WithColors(lipgloss.Color("#6df7c0"), lipgloss.Color("#26d39a")),
	)
	prg.SetWidth(restoreProgressBarWidth(pm))
	return prg.ViewAs(percent)
}

func restoreProgressColumnWidth(pm ProgramModel) int {
	return max(0, pm.width-restoreColumnDBWidth-restoreColumnCountWidth-2*restoreColumnGap)
}

func restoreProgressBarWidth(pm ProgramModel) int {
	return max(0, restoreProgressColumnWidth(pm)-2)
}

func restoreProgressionTicker() tea.Cmd {
	return tea.Tick(time.Second*1, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (pm *ProgramModel) restoreExecute() tea.Msg {
	a := &pm.restoreSelectionState.result
	for adx, adv := range *a {
		if adv.selected {
			for bdx, bdv := range adv.collections {
				if bdv.selected {
					wg.Go(func() {
						operations.RestoreCollection(bdv.filePath, adv.name, bdv.name, func(rc, tc int) {
							pm.restoreSelectionState.result[adx].collections[bdx].restorecount = rc
							pm.restoreSelectionState.result[adx].collections[bdx].totalcount = tc
						})
					})
				}
			}
		}
	}
	wg.Wait()
	return restoreCompleteMsg{}
}
