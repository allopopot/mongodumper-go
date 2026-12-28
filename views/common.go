package views

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

var highlightStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#00b8a1")).Bold(true)

func RenderAppTitle(width int, height int) string {
	var sdx strings.Builder

	var s string = ""
	s += fmt.Sprintf("// MONGODUMPER (%dx%d) //", width, height)
	s += strings.Repeat("/", width)
	s += "\n\n"

	var headerColor = lipgloss.Blend1D(len(s), lipgloss.Color("#00b8a1"), lipgloss.Color("#2f9f3d"))
	stringParts := strings.Split(s, "")

	for adx, adv := range stringParts {
		s := lipgloss.NewStyle().Foreground(headerColor[adx])
		sdx.WriteString(s.Render(string(adv)))
	}
	return sdx.String()
}

// paneItemCapacity returns how many list items fit in a selection pane
// below its two-line header, given the pane height used by the selection
// views (pm.height-4 including border, plus the header and the trailing
// newline of the last item line).
func paneItemCapacity(pm ProgramModel) int {
	return max(1, pm.height-9)
}

// scrollWindow returns the [start, end) window of a list of total items
// that keeps cursor visible, scrolling so the cursor stays centered once
// it moves away from the edges.
func scrollWindow(cursor int, total int, capacity int) (int, int) {
	if total <= capacity {
		return 0, total
	}
	if cursor < 0 {
		cursor = 0
	}
	if cursor > total-1 {
		cursor = total - 1
	}
	start := cursor - capacity/2
	if start > total-capacity {
		start = total - capacity
	}
	if start < 0 {
		start = 0
	}
	return start, start + capacity
}
