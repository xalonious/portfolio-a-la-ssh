package ui

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	swatContact = 0.24
	swatRecoil  = 0.58
	swatLand    = 0.88
)

type tabSpan struct {
	left  int
	right int
}

func (m Model) tabLabel(i int) string {
	switch {
	case m.width < 46:
		return strings.ToUpper(tabs[i].Short[:1])
	case m.width < 64:
		return tabs[i].Short
	default:
		return tabs[i].Full
	}
}

func (m Model) tabSpans() []tabSpan {
	spans := make([]tabSpan, len(tabs))
	left := 0
	for i := range tabs {
		right := left + lipgloss.Width(m.tabLabel(i)) + 4
		spans[i] = tabSpan{left: left, right: right}
		left = right + 1
	}
	return spans
}

func (m Model) tabHighlight(spans []tabSpan) tabSpan {
	target := spans[m.active]
	swat := m.motion.swat
	if swat.direction == 0 || m.motion.progress >= swatLand {
		return target
	}
	travel := math.Max(0, (m.motion.progress-swatContact)/(swatLand-swatContact))
	travel = 1 - (1-travel)*(1-travel)
	return tabSpan{
		left:  swat.from.left + int(math.Round(float64(target.left-swat.from.left)*travel)),
		right: swat.from.right + int(math.Round(float64(target.right-swat.from.right)*travel)),
	}
}

func (m Model) renderTabs() string {
	if m.motion.swat.direction == 0 || m.motion.progress >= swatLand {
		names := make([]string, len(tabs))
		for i := range tabs {
			style := inactiveTabStyle
			if section(i) == m.active {
				style = activeTabStyle
			}
			names[i] = style.Render(m.tabLabel(i))
		}
		return lipgloss.JoinHorizontal(lipgloss.Top, names...)
	}

	spans := m.tabSpans()
	highlight := m.tabHighlight(spans)
	var rail strings.Builder
	for i := range tabs {
		rail.WriteString("  " + m.tabLabel(i) + "   ")
	}
	cells := []rune(rail.String())

	var line strings.Builder
	active := activeTabStyle.Padding(0).Margin(0)
	inactive := inactiveTabStyle.Padding(0).Margin(0)
	target := spans[m.active]
	previous := &inactive
	start := 0
	for x := range cells {
		style := &inactive
		switch {
		case x >= highlight.left && x < highlight.right:
			style = &active
		case x >= target.left && x < target.right:
			style = &accentStyle
		}
		if style != previous {
			if start < x {
				line.WriteString(previous.Render(string(cells[start:x])))
			}
			previous, start = style, x
		}
	}
	line.WriteString(previous.Render(string(cells[start:])))
	return line.String()
}
