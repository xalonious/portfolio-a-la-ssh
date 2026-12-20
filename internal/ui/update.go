package ui

import tea "github.com/charmbracelet/bubbletea"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		if m.exiting {
			return m, nil
		}
		if key == "q" {
			m.exiting = true
			m.motion = newMotion(outroDuration, 0, nil)
			m.motionID++
			return m, m.tickMotion()
		}
		if !m.introDone {
			switch key {
			case "enter", " ":
				m.introDone = true
				cmd := m.animatePanel(tabDuration, -1, nil)
				return m, cmd
			case "esc":
				return m, tea.Quit
			}
			return m, nil
		}

		switch key {
		case "tab", "right", "l":
			if !m.detailOpen {
				cmd := m.switchSection(1)
				return m, cmd
			}

		case "shift+tab", "left", "h":
			if !m.detailOpen {
				cmd := m.switchSection(-1)
				return m, cmd
			}

		case "up", "k":
			m.motion = motion{}
			if m.listTab() {
				if m.cursor > 0 {
					m.cursor--
				}
				m.ensureCursorVisible()
			} else if m.scrollOffset > 0 {
				m.scrollOffset--
			}

		case "down", "j":
			m.motion = motion{}
			if m.listTab() {
				if m.cursor < m.maxCursor() {
					m.cursor++
				}
				m.ensureCursorVisible()
			} else {
				m.scrollOffset++
			}

		case "pgup":
			m.motion = motion{}
			m.scrollOffset -= 5

		case "pgdown":
			m.motion = motion{}
			m.scrollOffset += 5

		case "enter":
			if m.active == projectsSection && !m.detailOpen && len(m.portfolio.Projects) > 0 {
				outgoing := m.capturePanel()
				m.listOffset = m.scrollOffset
				m.detailOpen = true
				m.scrollOffset = 0
				cmd := m.animatePanel(detailDuration, 1, outgoing)
				return m, cmd
			}

		case "esc", "backspace":
			if m.detailOpen {
				outgoing := m.capturePanel()
				m.detailOpen = false
				m.scrollOffset = m.listOffset
				m.ensureCursorVisible()
				m.clampScrollOffset()
				cmd := m.animatePanel(detailDuration, -1, outgoing)
				return m, cmd
			}
		}
		m.clampScrollOffset()

	case tea.WindowSizeMsg:
		if m.exiting {
			m.width, m.height = msg.Width, msg.Height
			return m, nil
		}
		if m.introDone && (m.width != msg.Width || m.height != msg.Height) {
			m.motion = motion{}
		}
		m.width = msg.Width
		m.height = msg.Height
		if m.cursor > m.maxCursor() {
			m.cursor = m.maxCursor()
		}
		m.ensureCursorVisible()
		m.clampScrollOffset()

	case tickMsg:
		if m.exiting {
			return m, nil
		}
		m.frame++
		return m, tick()

	case motionTickMsg:
		if msg.id != m.motionID || m.motion.started.IsZero() {
			return m, nil
		}
		elapsed := msg.now.Sub(m.motion.started)
		if elapsed >= m.motion.duration {
			if m.exiting {
				m.motion.progress = 1
				return m, tea.Quit
			}
			m.motion = motion{}
			return m, nil
		}
		m.motion.progress = float64(elapsed) / float64(m.motion.duration)
		return m, m.tickMotion()

	case projectsMsg:
		m.loadProjects = nil
		m.portfolio.Projects = msg.projects
		m.projectsErr = msg.err != nil

	case profileMsg:
		m.loadProfile = nil
		m.portfolio.Profile = msg.profile
		m.profileErr = msg.err != nil
		m.clampScrollOffset()

	case presenceTickMsg:
		return m, fetchPresence()

	case presenceMsg:
		if msg.err == nil {
			m.presence = msg.presence
			m.hasPresence = true
		}
		return m, presenceTick()
	}

	return m, nil
}
