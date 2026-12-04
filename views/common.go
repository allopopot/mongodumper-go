package views

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// var headerColor = lipgloss.Blend1D(10, lipgloss.Green, lipgloss.Blue)
// var headerStyle = lipgloss.NewStyle().BorderForegroundBlend(header)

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
