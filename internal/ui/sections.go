package ui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m Model) renderContent(width int) string {
	switch m.active {
	case aboutSection:
		return m.renderAbout(width)
	case careerSection:
		return m.renderCareer(width)
	case projectsSection:
		if m.detailOpen {
			return m.renderProjectDetail(width)
		}
		return m.renderProjects(width)
	case stackSection:
		return m.renderStack(width)
	case contactSection:
		return m.renderContact(width)
	default:
		return ""
	}
}

func (m Model) renderAbout(width int) string {
	var b strings.Builder
	b.WriteString(sectionTitle("The story so far"))
	b.WriteString("\n\n")
	for _, paragraph := range m.portfolio.Story {
		b.WriteString(wrap(paragraph, width))
		b.WriteString("\n\n")
	}

	b.WriteString(sectionTitle("What I do"))
	b.WriteString("\n")
	for i, item := range m.portfolio.Focus {
		b.WriteString(fmt.Sprintf("  %s %s\n", accentStyle.Render(fmt.Sprintf("%02d", i+1)), item))
	}

	b.WriteString("\n")
	b.WriteString(sectionTitle("Primary stack"))
	b.WriteString("\n")
	switch status := m.profileStatus(); {
	case status != "":
		b.WriteString(status)
	case len(m.portfolio.Profile.PrimaryStack) == 0:
		b.WriteString(dimStyle.Render("No primary technologies are published yet."))
	default:
		b.WriteString(renderTags(m.portfolio.Profile.PrimaryStack, width))
	}
	return b.String()
}

func (m Model) renderProjects(width int) string {
	var b strings.Builder
	b.WriteString(sectionTitle("Selected work"))
	b.WriteString("\n")
	if m.loadProjects != nil {
		b.WriteString(m.loadingPulse("Loading published projects"))
		return b.String()
	}

	b.WriteString(dimStyle.Render("Everything I've built over the years. Each one taught me something new."))
	b.WriteString("\n\n")

	if m.projectsErr {
		b.WriteString(labelStyle.Render("Projects are temporarily unavailable."))
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("Please reconnect in a moment to try again."))
		return b.String()
	}
	if len(m.portfolio.Projects) == 0 {
		b.WriteString(dimStyle.Render("No published projects are available right now."))
		return b.String()
	}

	for i, project := range m.portfolio.Projects {
		selected := i == m.cursor
		prefix := "  "
		name := labelStyle.Render(project.Title)
		if selected {
			prefix = selectedStyle.Render("> ")
			name = selectedStyle.Render(project.Title)
		}

		b.WriteString(prefix + name + "\n")
		b.WriteString("  " + dimStyle.Render(truncate(project.Description, width-4)))
		b.WriteString("\n")
		b.WriteString("  " + dimStyle.Render(truncate(strings.Join(project.Tech, " / "), width-4)))
		b.WriteString("\n\n")
	}
	return b.String()
}

func (m *Model) ensureCursorVisible() {
	if !m.listTab() || len(m.portfolio.Projects) == 0 {
		return
	}

	width, visibleLines := m.contentMetrics()
	selectedStart, selectedEnd := m.projectLineRange(width, m.cursor)
	if selectedStart < m.scrollOffset {
		m.scrollOffset = selectedStart
		return
	}
	if selectedEnd >= m.scrollOffset+visibleLines {
		m.scrollOffset = selectedEnd - visibleLines + 1
	}
	if m.scrollOffset < 0 {
		m.scrollOffset = 0
	}
	m.clampScrollOffset()
}

func (m *Model) clampScrollOffset() {
	if m.width <= 0 || m.height <= 0 {
		m.scrollOffset = 0
		return
	}

	width, visibleLines := m.contentMetrics()
	totalLines := lipgloss.Height(m.renderContent(width))
	maxOffset := totalLines - visibleLines
	if maxOffset < 0 {
		maxOffset = 0
	}

	if m.scrollOffset < 0 {
		m.scrollOffset = 0
		return
	}
	if m.scrollOffset > maxOffset {
		m.scrollOffset = maxOffset
	}
}

func (m Model) contentMetrics() (int, int) {
	return m.panelWidth(), m.panelHeight(m.renderHeader(), m.renderTabs()) - 4
}

func (m Model) projectLineRange(width, index int) (int, int) {
	line := 3
	for i := range m.portfolio.Projects {
		blockLines := 4
		if i == index {
			return line, line + blockLines - 1
		}
		line += blockLines
	}
	return line, line
}

func (m Model) renderProjectDetail(width int) string {
	projects := m.portfolio.Projects
	if m.cursor < 0 || m.cursor >= len(projects) {
		return ""
	}

	project := projects[m.cursor]
	var b strings.Builder
	b.WriteString(dimStyle.Render("esc back to projects"))
	b.WriteString("\n\n")
	b.WriteString(sectionTitle(project.Title))
	b.WriteString("\n\n")
	b.WriteString(wrap(project.Description, width))
	b.WriteString("\n\n")
	b.WriteString(labelStyle.Render("Stack"))
	b.WriteString("\n")
	b.WriteString(renderTags(project.Tech, width))
	b.WriteString("\n\n")
	if project.CaseStudy != "" {
		b.WriteString(labelStyle.Render("Case study"))
		b.WriteString("\n")
		b.WriteString("  " + terminalLink(project.CaseStudy, "View the case study"))
		b.WriteString("\n")
	}
	if project.Repo != "" {
		if project.CaseStudy != "" {
			b.WriteString("\n")
		}
		b.WriteString(labelStyle.Render("Repo"))
		b.WriteString("\n")
		b.WriteString("  " + terminalLink(project.Repo, "View the repository"))
		b.WriteString("\n")
	}
	return b.String()
}

var technologyCategoryColor = regexp.MustCompile("^#[0-9A-Fa-f]{6}$")

func (m Model) renderStack(width int) string {
	var b strings.Builder
	b.WriteString(sectionTitle("Tools of the trade"))
	b.WriteString("\n\n")
	if status := m.profileStatus(); status != "" {
		return b.String() + status
	}
	groups := m.portfolio.Profile.TechGroups
	if len(groups) == 0 {
		return b.String() + dimStyle.Render("No technologies are published in the stack yet.")
	}
	for i, group := range groups {
		if i > 0 {
			b.WriteString("\n\n")
		}
		style := labelStyle
		if technologyCategoryColor.MatchString(group.Color) {
			style = style.Foreground(lipgloss.Color(group.Color))
		}
		b.WriteString(style.Render(ansi.Wrap(group.Name, width, "")))
		b.WriteString("\n")
		names := make([]string, 0, len(group.Technologies))
		for _, technology := range group.Technologies {
			names = append(names, technology.Name)
		}
		b.WriteString(renderTags(names, width))
	}
	return b.String()
}

func (m Model) profileStatus() string {
	if m.loadProfile != nil {
		return m.loadingPulse("Loading published profile")
	}
	if m.profileErr {
		return dimStyle.Render("Profile temporarily unavailable.")
	}
	return ""
}

func (m Model) loadingPulse(message string) string {
	pulse := [...]string{"▄▂▁", "▂▄▂", "▁▂▄", "▁▁▂", "▁▁▁", "▂▁▁"}
	return dimStyle.Render(message) + " " + accentStyle.Render(pulse[(m.frame/2)%len(pulse)])
}

func (m Model) renderContact(width int) string {
	var b strings.Builder
	b.WriteString(sectionTitle("Let's work together"))
	b.WriteString("\n\n")
	b.WriteString(wrap("Have a project in mind, a question, or just want to say hello? You can reach me through any of these channels.", width))
	b.WriteString("\n\n")

	for _, link := range m.portfolio.Contact {
		prefix := fmt.Sprintf("  %-8s ", labelStyle.Render(link.Label+":"))
		label := truncate(link.URL, width-lipgloss.Width(prefix))
		b.WriteString(prefix + terminalLink(link.URL, label) + "\n\n")
	}
	return b.String()
}
