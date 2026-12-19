package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}

	if m.exiting {
		return m.renderFarewell()
	}
	if !m.introDone {
		return m.renderIntro()
	}

	if m.width < 42 || m.height < 12 {
		return appStyle.Width(m.width).Render("Xander\nresize terminal")
	}

	body := m.renderLayout()
	return m.paintViewport(body)
}

func (m Model) renderLayout() string {
	header := m.renderHeader()
	tabs := m.renderTabs()
	bodyHeight := m.panelHeight(header, tabs)
	body := m.renderPanel(m.panelWidth(), bodyHeight)

	if m.hasMascotSidebar() {
		decor := m.renderDecor(bodyHeight, 22)
		body = lipgloss.JoinHorizontal(lipgloss.Top, decor, bgSpaces(2, bodyHeight), body)
	}

	layout := lipgloss.JoinVertical(lipgloss.Left, header, tabs, body)
	return lipgloss.NewStyle().PaddingLeft(2).Render(layout)
}

func (m Model) panelWidth() int {
	if m.hasMascotSidebar() {
		return m.width - 22 - 2 - 5 - 6
	}
	return max(24, m.width-10)
}

func (m Model) hasMascotSidebar() bool {
	return m.width >= 78 && m.height >= 19
}

func (m Model) panelHeight(header, tabs string) int {
	used := lipgloss.Height(header) + lipgloss.Height(tabs)
	return max(6, m.height-used-2)
}

func (m Model) paintViewport(body string) string {
	lines := strings.Split(body, "\n")
	footerLines := strings.Split(m.renderFooter(), "\n")
	bodyHeight := m.height - len(footerLines)
	if bodyHeight < 1 {
		bodyHeight = 1
	}
	if len(lines) > bodyHeight {
		lines = lines[:bodyHeight]
	}
	for len(lines) < bodyHeight {
		lines = append(lines, "")
	}

	for i, line := range lines {
		lines[i] = paintLine(line, m.width)
	}

	for _, line := range footerLines {
		lines = append(lines, paintLine("  "+line, m.width))
	}
	return strings.Join(lines, "\n") + "\x1b[0m"
}
