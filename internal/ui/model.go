package ui

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/xalonious/portfolio-a-la-ssh/internal/content"
	"github.com/xalonious/portfolio-a-la-ssh/internal/presence"
)

type section int

const (
	aboutSection section = iota
	careerSection
	projectsSection
	stackSection
	contactSection
)

type Model struct {
	width        int
	height       int
	active       section
	cursor       int
	frame        int
	introDone    bool
	exiting      bool
	motion       motion
	motionID     uint64
	detailOpen   bool
	scrollOffset int
	listOffset   int
	portfolio    content.Portfolio
	loadProjects func() ([]content.Project, error)
	projectsErr  bool
	loadProfile  func() (content.Profile, error)
	profileErr   bool
	presence     presence.Presence
	hasPresence  bool
}

type tab struct {
	Full    string
	Short   string
	Minimal string
}

var tabs = []tab{
	{Full: "About", Short: "About", Minimal: "A"},
	{Full: "Experience", Short: "Career", Minimal: "E"},
	{Full: "Projects", Short: "Work", Minimal: "P"},
	{Full: "Stack", Short: "Stack", Minimal: "S"},
	{Full: "Contact", Short: "Contact", Minimal: "C"},
}

func New(width, height int, portfolio content.Portfolio, loadProjects func() ([]content.Project, error), loadProfile func() (content.Profile, error)) Model {
	return Model{
		width:        width,
		height:       height,
		motion:       newMotion(introDuration, 1, nil),
		portfolio:    portfolio,
		loadProjects: loadProjects,
		loadProfile:  loadProfile,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tick(), m.tickMotion(), fetchPresence(), m.fetchProjects(), m.fetchProfile())
}

type tickMsg time.Time
type presenceTickMsg time.Time
type presenceMsg struct {
	presence presence.Presence
	err      error
}

type projectsMsg struct {
	projects []content.Project
	err      error
}

func (m Model) fetchProjects() tea.Cmd {
	if m.loadProjects == nil {
		return nil
	}
	return func() tea.Msg {
		projects, err := m.loadProjects()
		return projectsMsg{projects: projects, err: err}
	}
}

type profileMsg struct {
	profile content.Profile
	err     error
}

func (m Model) fetchProfile() tea.Cmd {
	if m.loadProfile == nil {
		return nil
	}
	return func() tea.Msg {
		profile, err := m.loadProfile()
		return profileMsg{profile: profile, err: err}
	}
}

func tick() tea.Cmd {
	return tea.Tick(70*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func presenceTick() tea.Cmd {
	return tea.Tick(30*time.Second, func(t time.Time) tea.Msg {
		return presenceTickMsg(t)
	})
}

func fetchPresence() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()

		p, err := presence.Fetch(ctx)
		return presenceMsg{presence: p, err: err}
	}
}

func (m Model) listTab() bool {
	return m.active == projectsSection && !m.detailOpen
}

func (m Model) maxCursor() int {
	if m.active == projectsSection && len(m.portfolio.Projects) > 0 {
		return len(m.portfolio.Projects) - 1
	}
	return 0
}

func (m *Model) resetForSection() {
	m.cursor = 0
	m.detailOpen = false
	m.scrollOffset = 0
	m.listOffset = 0
}

func (m *Model) switchSection(direction int) tea.Cmd {
	previous := m.active
	spans := m.tabSpans()
	from := m.tabHighlight(spans)
	outgoing := m.capturePanel()
	m.active = (m.active + section(direction) + section(len(tabs))) % section(len(tabs))
	m.resetForSection()
	cmd := m.animatePanel(tabDuration, direction, outgoing)
	if cmd != nil {
		swatDirection := 1
		target := spans[m.active]
		if target.left < from.left || (target.left == from.left && m.active < previous) {
			swatDirection = -1
		}
		m.motion.swat = tabSwat{from: from, direction: swatDirection}
	}
	return cmd
}
