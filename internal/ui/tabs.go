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

func (m Model) tabLayout() (labels []string, padding int) {
	labels = make([]string, len(tabs))
	width := m.width - 2
	total := 0
	for i, tab := range tabs {
		labels[i] = tab.Full
		total += lipgloss.Width(tab.Full) + 5
	}
	if total <= width {
		return labels, 2
	}

	total = 0
	for i, tab := range tabs {
		labels[i] = tab.Short
		total += lipgloss.Width(tab.Short) + 3
	}
	if total <= width {
		return labels, 1
	}

	for i, tab := range tabs {
		labels[i] = tab.Minimal
	}
	return labels, 2
}

func (m Model) tabSpans() []tabSpan {
	labels, padding := m.tabLayout()
	spans := make([]tabSpan, len(labels))
	left := 0
	for i, label := range labels {
		right := left + lipgloss.Width(label) + 2*padding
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
	labels, padding := m.tabLayout()
	if m.motion.swat.direction == 0 || m.motion.progress >= swatLand {
		names := make([]string, len(tabs))
		for i, label := range labels {
			style := inactiveTabStyle
			if section(i) == m.active {
				style = activeTabStyle
			}
			names[i] = style.Padding(0, padding).Render(label)
		}
		return lipgloss.JoinHorizontal(lipgloss.Top, names...)
	}

	spans := m.tabSpans()
	highlight := m.tabHighlight(spans)
	var rail strings.Builder
	side := strings.Repeat(" ", padding)
	for _, label := range labels {
		rail.WriteString(side + label + side + " ")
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
