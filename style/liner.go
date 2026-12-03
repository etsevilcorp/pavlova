package style

import (
	"charm.land/lipgloss/v2"
	"charm.land/tone"
)

func Liner(s string) string {
	return lipgloss.NewStyle().
		Foreground(tone.Hazy).
		Faint(false).Render(s)
}
