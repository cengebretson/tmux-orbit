package main

import (
	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"fmt"
	"strings"
)

// A font proof independent of the user's tmux server.
type symbolPreview struct {
	width, height, frame, variant int
	paused                        bool
}

func (p symbolPreview) Init() tea.Cmd { return tick() }
func (p symbolPreview) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		p.width, p.height = v.Width, v.Height
	case pulse:
		if !p.paused {
			p.frame = (p.frame + 1) % len(orbyLoop)
		}
		return p, tick()
	case tea.KeyPressMsg:
		switch v.String() {
		case "esc", "q", "ctrl+c":
			return p, tea.Quit
		case "0", "1", "2", "3":
			p.variant = int(v.String()[0] - 48)
		case "space", " ":
			p.paused = !p.paused
		case "right", "left":
			step := 1
			if v.String() == "left" {
				step = -1
			}
			p.paused = true
			p.frame = (p.frame + len(orbyLoop) + step) % len(orbyLoop)
		}
	}
	return p, nil
}

func (p symbolPreview) View() tea.View {
	frame := int(orbyLoop[p.frame] - 'a')
	names := []string{"Classic", "Visor", "Scout", "Mini"}
	faces := strings.Fields("Think Blink Left Right Curious Focus Smile Grin Excited Wink Sleep Dream Surprise Love Loading Spark")
	icons := strings.Fields("Orbit Overview Terminal Agents History Search Input Blocked Review Done Idle Snooze Pin Folder Branch Session Window Split Preview Rename Ticket Jump Resume Close Detach Claude Expand Collapse Help Copy Waiting Working")
	tones := []string{muted, blue, mauve, green}
	lines := []string{paint("  "+string(rune(orbyBase+16))+"  ORBIT SYMBOLS    /    3.0", lavender, mantle, true) + paint("         Orby    "+fmt.Sprintf("%02d / %02d", p.frame+1, len(orbyLoop)), muted, mantle, false), ""}
	var head, live string
	for v, name := range names {
		bg := mantle
		if v == p.variant {
			bg = surface
		}
		head += paint(fmt.Sprintf("  %d  %-13s", v, name), tones[v], bg, true)
		live += paint("  "+orbyGlyph(v, frame)+"  Working      ", blue, bg, false)
	}
	if p.height >= 26 && p.variant > 0 {
		// The second bank of 105 outlines preserves the original v2 shapes.
		for _, cut := range []struct {
			version string
			offset  rune
		}{{"2.0", 105}, {"3.0", 0}} {
			robot := string([]rune(orbyGlyph(p.variant, frame))[0] + cut.offset)
			icon := func(index rune) string { return string(orbyBase + index + cut.offset) }
			lines = append(lines, paint("  "+cut.version+"   ", muted, mantle, false)+
				paint(" "+robot+" scripts ", mantle, peach, false)+
				paint("    "+icon(17)+"  Overview    "+icon(104)+"  Codex    "+icon(29)+"  Directory    "+icon(30)+"  Git", text, mantle, true))
		}
		lines = append(lines, "", "")
	}
	lines = append(lines, head, live, "")
	label := "Satellite"
	if frame < 16 {
		label = faces[frame]
	}
	lines = append(lines, paint("  "+names[p.variant]+"   /   "+label, tones[p.variant], mantle, true))
	for j := 0; j < 16; j += 4 {
		row := ""
		for k := j; k < j+4; k++ {
			tone, bg := text, mantle
			if k == frame {
				bg = surface
				tone = blue
			}
			row += paint(fmt.Sprintf("  %s  %-13s", orbyGlyph(p.variant, k), faces[k]), tone, bg, false)
		}
		lines = append(lines, row)
	}
	lines = append(lines, "", paint("  Interface    /    2.0  3.0", lavender, mantle, true)+paint("        "+string(rune(orbyBase+104))+"  Codex", blue, mantle, false))
	for j := 0; j < 32; j += 4 {
		row := ""
		for k := j; k < j+4; k++ {
			tone := text
			switch icons[k] {
			case "Input":
				tone = peach
			case "Blocked":
				tone = red
			case "Done":
				tone = green
			case "Review", "Snooze":
				tone = mauve
			case "Working":
				tone = blue
			}
			row += paint("  "+string(rune(orbyBase+105+16+k))+" ", muted, mantle, false) + paint(string(rune(orbyBase+16+k))+fmt.Sprintf("  %-11s", icons[k]), tone, mantle, false)
		}
		lines = append(lines, row)
	}
	if p.height >= len(lines)+4 {
		var header strings.Builder
		header.WriteString("  Header  ")
		for cp := rune(0xF51E4); cp <= 0xF51EE; cp++ {
			header.WriteString("  ")
			header.WriteRune(cp)
		}
		lines = append(lines, "", paint(header.String(), blue, mantle, false))
	}
	action := "Pause"
	if p.paused {
		action = "Play"
	}
	lines = append(lines, "", paint("  0–3  Choose     Space  "+action+"     ← →  Step     Esc  Close", muted, mantle, false))
	for i, line := range lines {
		lines[i] = line + strings.Repeat(" ", max(0, 72-l.Width(line)))
	}
	content := strings.Join(lines, "\n")
	if p.width < 72 || p.height < len(lines) {
		content = "Resize to 72 × 22   ·   Esc closes"
	}
	v := tea.NewView(l.Place(p.width, p.height, l.Center, l.Center, content, l.WithWhitespaceStyle(l.NewStyle().Background(l.Color(mantle)))))
	v.AltScreen = true
	return v
}
