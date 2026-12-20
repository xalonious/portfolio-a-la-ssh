package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/xalonious/portfolio-a-la-ssh/internal/content"
)

func (m Model) renderCareer(width int) string {
	heading := sectionTitle("Experience & Education")
	if status := m.profileStatus(); status != "" {
		return heading + "\n\n" + status
	}

	sections := []string{heading}
	if experiences := m.portfolio.Profile.Experiences; len(experiences) > 0 {
		entries := make([]string, 0, len(experiences))
		for _, entry := range experiences {
			entries = append(entries, renderExperience(entry, width))
		}
		sections = append(sections, sectionTitle("Experience")+"\n\n"+strings.Join(entries, careerSeparator(width)))
	}
	if education := m.portfolio.Profile.Education; len(education) > 0 {
		entries := make([]string, 0, len(education))
		for _, entry := range education {
			details := []string{formatDateRange(entry.StartDate, entry.EndDate)}
			if entry.Specialisation != "" {
				details = append(details, entry.Specialisation)
			}
			entries = append(entries, renderCareerHeading(entry.Degree, entry.Institution, details, width)+"\n\n"+ansi.Wrap(entry.Description, width, ""))
		}
		sections = append(sections, sectionTitle("Education")+"\n\n"+strings.Join(entries, careerSeparator(width)))
	}
	if len(sections) == 1 {
		sections = append(sections, dimStyle.Render("No experience or education is published yet."))
	}
	return strings.Join(sections, "\n\n")
}

func renderExperience(entry content.Experience, width int) string {
	details := []string{formatDateRange(entry.StartDate, entry.EndDate)}
	if entry.EmploymentType != "" {
		details = append(details, entry.EmploymentType)
	}
	blocks := []string{
		renderCareerHeading(entry.Title, entry.Company, details, width),
		ansi.Wrap(entry.Description, width, ""),
	}
	if len(entry.Statistics) > 0 {
		blocks = append(blocks, renderStatistics(entry.Statistics, width))
	}
	if len(entry.Achievements) > 0 {
		achievements := make([]string, 0, len(entry.Achievements))
		for _, item := range entry.Achievements {
			achievements = append(achievements,
				labelStyle.Render(ansi.Wrap(item.Title, width, ""))+"\n"+ansi.Wrap(item.Description, width, ""))
		}
		blocks = append(blocks, accentStyle.Render("Selected achievements")+"\n"+strings.Join(achievements, "\n\n"))
	}
	if len(entry.Technologies) > 0 {
		blocks = append(blocks, renderTags(entry.Technologies, width))
	}
	return strings.Join(blocks, "\n\n")
}

func renderCareerHeading(title, organisation string, details []string, width int) string {
	return titleStyle.Render(ansi.Wrap(title, width, "")) + "\n" +
		accentStyle.Render(ansi.Wrap(organisation, width, "")) + "\n" +
		dimStyle.Render(ansi.Wrap(strings.Join(details, " · "), width, ""))
}

func careerSeparator(width int) string {
	return "\n\n" + dimStyle.Render(strings.Repeat("─", min(width, 24))) + "\n\n"
}

func renderStatistics(statistics []content.Statistic, width int) string {
	const gap = "   "
	gapWidth := lipgloss.Width(gap)
	columns, cellWidth := 1, width
	if width >= 2*21+gapWidth && len(statistics) > 1 {
		columns = 2
		cellWidth = (width - gapWidth) / columns
	}
	var cells []string
	for _, stat := range statistics {
		value := accentStyle.Render(stat.Value)
		label := dimStyle.Render(stat.Label)
		cells = append(cells, ansi.Wrap(value+"  "+label, cellWidth, ""))
	}
	var rows []string
	for i := 0; i < len(cells); i += columns {
		row := cells[i]
		if columns == 2 && i+1 < len(cells) {
			left := lipgloss.NewStyle().Width(cellWidth + gapWidth).Render(row)
			row = lipgloss.JoinHorizontal(lipgloss.Top, left, cells[i+1])
		}
		rows = append(rows, row)
	}
	return strings.Join(rows, "\n")
}

func formatProfileDate(value string) string {
	if len(value) == 7 {
		if date, err := time.Parse("2006-01", value); err == nil && date.Year() > 0 {
			return date.Format("Jan 2006")
		}
	}
	return value
}

func formatDateRange(start string, end *string) string {
	finish := "Present"
	if end != nil {
		finish = formatProfileDate(*end)
	}
	return formatProfileDate(start) + " — " + finish
}
