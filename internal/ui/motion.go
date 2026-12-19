package ui

import (
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	introDuration  = 1600 * time.Millisecond
	tabDuration    = 420 * time.Millisecond
	detailDuration = 250 * time.Millisecond
	outroDuration  = 2100 * time.Millisecond
	motionInterval = 30 * time.Millisecond
	sweepSkew      = 6
)

type motion struct {
	started   time.Time
	duration  time.Duration
	progress  float64
	direction int
	outgoing  []string
	swat      tabSwat
}

type tabSwat struct {
	from      tabSpan
	direction int
}

type motionTickMsg struct {
	id  uint64
	now time.Time
}

func newMotion(duration time.Duration, direction int, outgoing []string) motion {
	return motion{started: time.Now(), duration: duration, direction: direction, outgoing: outgoing}
}

func (m Model) tickMotion() tea.Cmd {
	id := m.motionID
	return tea.Tick(motionInterval, func(now time.Time) tea.Msg {
		return motionTickMsg{id: id, now: now}
	})
}

func (m Model) capturePanel() []string {
	if m.width < 42 || m.height < 12 {
		return nil
	}
	if !m.motion.started.IsZero() && m.motion.progress == 0 {
		return m.motion.outgoing
	}
	width, lines := m.contentMetrics()
	return strings.Split(applyScroll(m.renderContent(width), m.scrollOffset, lines), "\n")
}

func (m *Model) animatePanel(duration time.Duration, direction int, outgoing []string) tea.Cmd {
	m.motion = motion{}
	if m.width < 42 || m.height < 12 {
		return nil
	}
	m.motion = newMotion(duration, direction, outgoing)
	m.motionID++
	return m.tickMotion()
}

func (a motion) sweepColumn(width, delay int) int {
	progress := a.progress
	if a.swat.direction != 0 {
		progress = math.Max(0, (progress-swatContact)/(1-swatContact))
	}
	remaining := 1 - progress
	distance := int((1-remaining*remaining)*float64(width+sweepSkew+1)) - delay - 1
	if a.direction > 0 {
		return width - 1 - distance
	}
	return distance
}

func (a motion) sweepRow(incoming string, row, width, visibleLines int) string {
	var outgoing string
	if row < len(a.outgoing) {
		outgoing = a.outgoing[row]
	}
	head := a.sweepColumn(width, row*sweepSkew/max(1, visibleLines-1))
	if head < 0 {
		if a.direction > 0 {
			return incoming
		}
		return outgoing
	}
	if head >= width {
		if a.direction > 0 {
			return outgoing
		}
		return incoming
	}

	left, right := incoming, outgoing
	if a.direction > 0 {
		left, right = outgoing, incoming
	}
	left = ansi.Truncate(clampLine(left, width), head, "")
	right = panelSuffix(clampLine(right, width), head+1, width)
	beam := dimStyle.Render("│")
	if row%4 == 0 {
		beam = accentStyle.Render("╎")
	}
	return left + strings.Repeat(" ", head-lipgloss.Width(left)) + beam + right
}

func panelSuffix(line string, start, width int) string {
	cells := lipgloss.Width(line) - start
	if cells <= 0 {
		return strings.Repeat(" ", width-start)
	}
	suffix := ansi.TruncateLeft(line, start, "")
	if crossing := lipgloss.Width(suffix) - cells; crossing > 0 {
		suffix = ansi.TruncateLeft(line, start+crossing, "")
	}
	return strings.Repeat(" ", cells-lipgloss.Width(suffix)) + suffix + strings.Repeat(" ", width-start-cells)
}

func (a motion) sweepBorder(width int) string {
	head := a.sweepColumn(width, 0)
	if head < 0 || head >= width {
		return borderLine("╭", "╮", width)
	}
	trailStart, trailEnd := head, head
	if a.direction > 0 {
		trailEnd = min(width-1, head+5)
	} else {
		trailStart = max(0, head-5)
	}
	border := lipgloss.NewStyle().Foreground(theme.border)
	marker := "◆"
	if a.swat.direction != 0 {
		marker = "━"
	}
	return border.Render("╭"+strings.Repeat("─", trailStart+2)) +
		dimStyle.Render(strings.Repeat("━", head-trailStart)) +
		accentStyle.Render(marker) +
		dimStyle.Render(strings.Repeat("━", trailEnd-head)) +
		border.Render(strings.Repeat("─", width+1-trailEnd)+"╮")
}
