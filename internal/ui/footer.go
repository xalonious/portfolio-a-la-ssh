package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderFooter() string {
	pairs := []string{
		footerKey("left/right") + " tabs",
	}

	switch {
	case m.detailOpen:
		pairs = append(pairs,
			footerKey("up/down")+" scroll",
			footerKey("esc")+" back",
		)
	case m.listTab():
		pairs = append(pairs,
			footerKey("up/down")+" select",
			footerKey("enter")+" open",
		)
	default:
		pairs = append(pairs,
			footerKey("up/down")+" scroll",
		)
	}

	pairs = append(pairs, footerKey("q")+" quit")
	width := m.width - 4
	hint := strings.Join(pairs, "    ")
	if lipgloss.Width(hint) > width {
		hint = strings.Join(pairs, " ")
	}

	privacy := terminalLink("https://"+m.portfolio.Domain+"/privacy", "Privacy policy")
	linkStart := width - lipgloss.Width(privacy)
	singleLine := lipgloss.Width(hint)+2 <= linkStart
	hintLimit := width
	if singleLine {
		hintLimit = linkStart - 2
	}

	if m.scrollOffset > 0 {
		withScroll := fmt.Sprintf("%s  scrolled +%d", hint, m.scrollOffset)
		if lipgloss.Width(withScroll) <= hintLimit {
			hint = withScroll
		}
	}

	if singleLine {
		return footerStyle.Render(hint) + strings.Repeat(" ", linkStart-lipgloss.Width(hint)) + privacy
	}
	return footerStyle.Render(hint) + "\n" + strings.Repeat(" ", linkStart) + privacy
}

func footerKey(key string) string {
	replacer := strings.NewReplacer("left/right", "<->", "up/down", "↑↓")
	return dimStyle.Render(replacer.Replace(key))
}
