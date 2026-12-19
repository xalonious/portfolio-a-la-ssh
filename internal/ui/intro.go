package ui

import (
	"math"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const introTitlePhase = 0.46

var introBanner = []string{
	"X   X  AAA  N   N DDDD  EEEEE RRRR ",
	" X X  A   A NN  N D   D E     R   R",
	"  X   AAAAA N N N D   D EEEE  RRRR ",
	" X X  A   A N  NN D   D E     R R  ",
	"X   X A   A N   N DDDD  EEEEE R  RR",
}

func (m Model) renderIntro() string {
	width, height := m.width, m.height
	progress := 1.0
	if !m.motion.started.IsZero() {
		progress = m.motion.progress
	}
	placements := make([][]introPlacement, height)
	prompt := introPrompt(m.frame, width)

	switch {
	case width >= 58 && height >= 19:
		top := max(1, (height-18)/2)
		title := introTitle(m.frame, math.Min(1, progress/introTitlePhase))
		putIntroBlock(placements, width, top, title)
		putIntroBlock(placements, width, top+5, dimStyle.Render("@"+m.portfolio.Handle+" / "+m.portfolio.Domain))
		putIntroBlock(placements, width, top+7, introMascot(m.frame))
		putIntroBlock(placements, width, top+17, prompt)
		paintIntroOrbit(placements, width, float64(top+2), float64(len(introBanner[0]))/2+11, 4.3, progress)
		paintIntroConstellation(placements, width, height, m.frame)
	case width >= 24 && height >= 12:
		top := (height - 12) / 2
		putIntroBlock(placements, width, top, introCompactTitle(m.frame))
		putIntroBlock(placements, width, top+2, introMascot(m.frame))
		putIntroBlock(placements, width, top+11, prompt)
		paintIntroOrbit(placements, width, float64(top)+0.5, 14, 1.5, progress)
	default:
		if width >= 6 && height >= 3 {
			putIntroBlock(placements, width, height/2-1, introCompactTitle(m.frame))
		}
		putIntroBlock(placements, width, min(height-1, height/2+1), prompt)
	}

	lines := make([]string, height)
	for i := range lines {
		lines[i] = paintLine(renderIntroLine(width, placements[i]), width)
	}
	return strings.Join(lines, "\n") + "\x1b[0m"
}

type introPlacement struct {
	x    int
	text string
}

func introTitle(frame int, progress float64) string {
	var b strings.Builder
	glowCol := frame % len(introBanner[0])
	center := len(introBanner[0]) / 2
	for y, line := range introBanner {
		if y > 0 {
			b.WriteByte('\n')
		}
		for x, ch := range line {
			if ch == ' ' {
				b.WriteByte(' ')
				continue
			}
			style := accentStyle
			if progress < 1 {
				edge := int(progress*float64(center+10)) - y/2
				distance := abs(x - center)
				switch {
				case distance > edge+2:
					b.WriteByte(' ')
					continue
				case distance > edge:
					ch, style = '·', dimStyle
				case distance >= edge-1:
					style = labelStyle
				}
			} else if abs(x-glowCol) <= 1 {
				style = labelStyle
			}
			b.WriteString(style.Render(string(ch)))
		}
	}
	return b.String()
}

func introCompactTitle(frame int) string {
	if (frame/8)%2 == 0 {
		return accentStyle.Render("Xander")
	}
	return labelStyle.Render("Xander")
}

func introPrompt(frame, width int) string {
	key := "enter"[:min(width, len("enter"))]
	style := labelStyle
	if (frame/7)%2 == 1 {
		style = accentStyle
	}
	if width < len("enter open portfolio") {
		return style.Render(key)
	}
	return style.Render(key) + dimStyle.Render(" open portfolio")
}

func paintIntroOrbit(lines [][]introPlacement, width int, centerY, radiusX, radiusY, progress float64) {
	const pass = 0.85
	centerX := float64(width-1) / 2
	radiusX = math.Min(radiusX, centerX-1)
	for comet := range 2 {
		head := sparkStyle.Render("✶")
		if comet == 1 {
			head = accentStyle.Render("✦")
		}
		for trail := range 9 {
			age := progress - float64(trail)*0.018
			if age < 0 || age >= pass {
				continue
			}
			angle := 2*math.Pi*age/pass + float64(comet)*math.Pi - 0.22
			sin, cos := math.Sincos(angle)
			ry := radiusY
			if sin < 0 {
				ry = math.Min(ry, centerY)
			}
			x := int(math.Round(centerX + radiusX*cos))
			y := int(math.Round(centerY + ry*sin + cos*0.55))
			if y < 0 || y >= len(lines) {
				continue
			}
			glyph := dimStyle.Render("·")
			switch {
			case trail == 0:
				glyph = head
			case trail < 4:
				glyph = accentStyle.Render("∙")
			}
			lines[y] = append(lines[y], introPlacement{x: x, text: glyph})
		}
	}
}

func paintIntroConstellation(lines [][]introPlacement, width, height, frame int) {
	for i := 0; i < min(52, width*height/36); i++ {
		x := 1 + introHash(i, 0, 0, 11)%(width-2)
		y := 1 + introHash(i, 0, 0, 23)%(height-2)
		ch := "·"
		style := dimStyle
		if (i+frame/4)%12 == 0 {
			ch = "✦"
			style = accentStyle
		}
		lines[y] = append(lines[y], introPlacement{x: x, text: style.Render(ch)})
	}
}

func putIntroBlock(lines [][]introPlacement, width, y int, block string) {
	x := max(0, (width-lipgloss.Width(block))/2)
	for i, text := range strings.Split(block, "\n") {
		row := y + i
		if row >= 0 && row < len(lines) && text != "" {
			lines[row] = append(lines[row], introPlacement{x: x, text: text})
		}
	}
}

func renderIntroLine(width int, placements []introPlacement) string {
	if len(placements) == 0 {
		return ""
	}

	sort.SliceStable(placements, func(i, j int) bool {
		return placements[i].x < placements[j].x
	})

	var b strings.Builder
	cursor := 0
	for _, placement := range placements {
		if placement.x < cursor {
			continue
		}
		b.WriteString(strings.Repeat(" ", placement.x-cursor))
		b.WriteString(placement.text)
		cursor = placement.x + lipgloss.Width(placement.text)
		if cursor >= width {
			break
		}
	}
	return b.String()
}
