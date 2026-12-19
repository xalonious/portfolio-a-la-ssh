package ui

import (
	"slices"
	"strings"
)

var mascotFrames = [][]string{
	{
		`    /\___/\     `,
		`   /  o o  \    `,
		`  ( == ^ == )   `,
		`   )       (    `,
		`  (         )   `,
		` (  )     (  )  `,
		`(___)-----(___) `,
		`      \___      `,
	},
	{
		`    /\___/\     `,
		`   /  - -  \    `,
		`  ( == ^ == )   `,
		`   )       (    `,
		`  (         )   `,
		` (  )     (  )  `,
		`(___)-----(___) `,
		`       ___/     `,
	},
	{
		`    /\___/\     `,
		`   /  o o  \    `,
		`  ( == ^ == )   `,
		`   )    \  (    `,
		`  (      \  )   `,
		` (  )     (  )  `,
		`(___)-----(___) `,
		`     ___/       `,
	},
	{
		`    /\___/\     `,
		`   /  ^ ^  \    `,
		`  ( == ^ == )   `,
		`   )       (    `,
		`  (         )   `,
		` (  )     (  )  `,
		`(___)-----(___) `,
		`      \___      `,
	},
}

func mascotFrame(frame int) []string {
	return mascotFrames[(frame/5)%len(mascotFrames)]
}

func introMascot(frame int) string {
	pose := mascotFrame(frame)
	style := accentStyle.Bold(false)
	lines := make([]string, len(pose))
	for i, line := range pose {
		lines[i] = style.Render(line)
	}
	return strings.Join(lines, "\n")
}

func (a motion) sidebarMascot(frame int) []string {
	if a.swat.direction == 0 {
		return mascotFrame(frame)
	}
	if a.progress >= swatRecoil {
		return mascotFrames[3]
	}
	pose := slices.Clone(mascotFrames[0])
	if a.swat.direction < 0 {
		pose[1] = `   / o o   \    `
		if a.progress >= swatContact {
			pose[3] = ` ╭─)       (    `
			pose[4] = ` ╰(         )   `
		}
	} else {
		pose[1] = `   /   o o \    `
		if a.progress >= swatContact {
			pose[3] = `   )       (─╮  `
			pose[4] = `  (         )╯  `
		}
	}
	return pose
}

func (a motion) miniMascot() (string, string) {
	ears := accentStyle.Render(` /\_/\ `)
	switch {
	case a.swat.direction == 0:
		return ears, accentStyle.Render("( o.o )")
	case a.progress >= swatRecoil:
		return ears, accentStyle.Render("( ^.^ )")
	case a.swat.direction < 0:
		return ears, accentStyle.Render("(o.o  )")
	default:
		return ears, accentStyle.Render("(  o.o)")
	}
}
