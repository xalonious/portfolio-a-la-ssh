package ui

import (
	"slices"
	"strings"
)

var farewellBanner = [...]string{
	"####   #   #  #####  #",
	"#   #   # #   #      #",
	"####     #    ####   #",
	"#   #    #    #       ",
	"####     #    #####  #",
}

var farewellPaw = [...][4]string{
	{
		`    /\___/\      ╭─╮`,
		`   /  ^ ^  \     ╰┬╯`,
		`  ( == ^ == )     │`,
		`   )       (──────╯`,
	},
	{
		`    /\___/\           ╭─╮`,
		`   /  ^ ^  \          ╰┬╯`,
		`  ( == ^ == )        ╭─╯`,
		`   )       (─────────╯`,
	},
}

var compactFarewellPoses = [...][3]string{
	{` /\_/\`, `( ^.^ )`, `(_____)`},
	{` /\_/\ ╷`, `( ^.^ )│`, `(_____)╯`},
	{` /\_/\   ╷`, `( ^.^ ) ╱`, `(_____)╯`},
}

func farewellCat(progress float64, large bool) (rows []string, center int) {
	wave := [...]int{0, 1, 2, 1, 2, 1, 0}
	pose := wave[min(len(wave)-1, int(progress*11))]
	if !large {
		return compactFarewellPoses[pose][:], 3
	}
	rows = slices.Clone(mascotFrames[3])
	if pose > 0 {
		copy(rows, farewellPaw[pose-1][:])
	}
	return rows, 7
}

func farewellLettering(width int, progress float64, large bool) ([]string, int) {
	if !large {
		const text = "bye!"
		width = min(width, len(text))
		return []string{text[:min(width, 1+int(progress*24))]}, width
	}
	width = len(farewellBanner[0])
	reveal := min(width, 1+int(progress*float64(width)*4))
	rows := make([]string, len(farewellBanner))
	for y, line := range farewellBanner {
		var row strings.Builder
		for x, cell := range line {
			if cell == '#' && abs(2*x-(width-1)) <= reveal {
				row.WriteRune('█')
			} else {
				row.WriteByte(' ')
			}
		}
		rows[y] = row.String()
	}
	return rows, width
}

func (m Model) renderFarewell() string {
	progress := m.motion.progress
	largeText := m.width >= len(farewellBanner[0])+4 && m.height >= 11
	text, textWidth := farewellLettering(m.width, progress, largeText)
	var cat []string
	center, gap := 0, 0
	if m.width >= 13 && m.height >= 5 {
		cat, center = farewellCat(progress, m.width >= 35 && m.height >= 17)
		gap = 1
		if len(cat) > 3 {
			gap = 2
		}
	}

	top := (m.height - len(cat) - gap - len(text)) / 2
	lines := make([]string, m.height)
	catStyle := accentStyle.Bold(false)
	textStyle := sparkStyle
	if progress >= 0.95 {
		catStyle, textStyle = dimStyle, dimStyle
	}
	for i, row := range cat {
		lines[top+i] = strings.Repeat(" ", (m.width-1)/2-center) + catStyle.Render(strings.TrimRight(row, " "))
	}
	for i, row := range text {
		lines[top+len(cat)+gap+i] = strings.Repeat(" ", (m.width-textWidth)/2) + textStyle.Render(row)
	}
	for i, line := range lines {
		lines[i] = paintLine(line, m.width)
	}
	return strings.Join(lines, "\n") + "\x1b[0m"
}
