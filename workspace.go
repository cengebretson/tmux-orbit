package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"
)

func (m *model) suggestion() string {
	q := m.cur().query
	if q == "" || len(m.list) == 0 {
		return ""
	}
	r := m.selected()
	for _, v := range []string{r.sname, r.wname, r.label, r.project, r.task, r.agent, r.command} {
		if len(v) > len(q) && strings.EqualFold(v[:len(q)], q) {
			return v[len(q):]
		}
	}
	return ""
}

func (m *model) highlight(s, fg, bg string, bold bool) string {
	q := m.cur().query
	if q == "" {
		return paint(s, fg, bg, bold)
	}
	hits := fuzzy.Find(q, []string{s})
	if len(hits) == 0 {
		return paint(s, fg, bg, bold)
	}
	var b strings.Builder
	start := 0
	for _, i := range hits[0].MatchedIndexes {
		_, n := utf8.DecodeRuneInString(s[i:])
		b.WriteString(paint(s[start:i], fg, bg, bold))
		b.WriteString(paint(s[i:i+n], peach, bg, true))
		start = i + n
	}
	b.WriteString(paint(s[start:], fg, bg, bold))
	return b.String()
}

func (m *model) identityTitle(r row) string {
	if r.kind == session {
		return m.icon("󰒋") + r.sname
	}
	return m.icon("󰆍") + r.location()
}

func (m *model) tree(r row, w int, on bool) string {
	bg, fg := base, text
	if r.key == m.hoverKey {
		bg = tint(blue)
	}
	if on {
		bg, fg = surface, sapphire
	}
	arrow := "▾"
	if m.closed[r.key] && m.cur().query == "" {
		arrow = "▸"
	}
	branch := "├─"
	if r.last {
		branch = "╰─"
	}
	prefix, name, right := "", "", ""
	switch r.kind {
	case session:
		prefix, name = arrow+" "+m.icon("󰒋"), r.sname
		right = paint(quantity(r.count, "window")+" ", muted, bg, false)
	case window:
		if r.single {
			arrow = " "
		} else {
			right = paint(quantity(r.count, "pane")+" ", muted, bg, false)
		}
		prefix = " " + branch + arrow + " " + r.index + "  "
		if r.current {
			prefix = " " + branch + arrow + " " + r.index + " ● "
		}
		name = r.wname
	case leaf:
		stem := " │   "
		if r.parentLast {
			stem = "     "
		}
		prefix = stem + branch + " " + r.number + "  "
		name = first(r.label, r.command)
	}
	extra := ""
	if !r.hasChildren() {
		if r.claimed || r.running || r.state != "" {
			if r.agent == "Claude" {
				prefix += "✳ "
			} else {
				prefix += m.icon("󰚩")
			}
			label, _, tone := m.badge(r.pane)
			if w < 54 {
				label = r.status()
			}
			right = m.pill(r.agent+" "+label, tone, tint(tone), bg)
			if !m.compact && w >= 56 {
				extra = first(projectName(r.project), r.task, r.activity)
			}
		} else {
			prefix += m.icon("󰆍")
			if r.single && r.command != name {
				right = paint(first(r.label, r.command)+" ", muted, bg, false)
			}
		}
	}
	left := paint(prefix, fg, bg, false) + m.highlight(name, fg, bg, on || r.kind == session)
	if extra != "" && extra != name && w-l.Width(left+right) > 15 {
		left += m.highlight("   ·  "+extra, muted, bg, false)
	}
	line := pair(left, right, w-2, bg)
	if on || r.key == m.hoverKey {
		return m.roundedRow(line, bg, base)
	}
	space := paint(" ", fg, bg, false)
	return space + line + space
}

func quantity(n int, word string) string {
	if n != 1 {
		word += "s"
	}
	return fmt.Sprintf("%d %s", n, word)
}

func (m *model) workspaceDetails(r row, w, h int) []string {
	var lines []string
	add := func(s, fg string, bold bool) { lines = append(lines, fill(paint("  "+s, fg, base, bold), w, base)) }
	var panes, windows []pane
	var projects []string
	seen := map[string]bool{}
	working, idle, waiting, total := 0, 0, 0, 0
	for _, p := range m.ps {
		if p.session != r.session || (r.kind == window && p.window != r.window) {
			continue
		}
		panes = append(panes, p)
		if len(windows) == 0 || windows[len(windows)-1].window != p.window {
			windows = append(windows, p)
		}
		if p.claimed || p.running {
			total++
			switch p.status() {
			case "Working":
				working++
			case "Idle":
				idle++
			}
		}
		if _, ok := priority[p.state]; ok && p.mark.until == 0 {
			waiting++
		}
		if p.project != "" && !seen[p.project] {
			seen[p.project] = true
			projects = append(projects, p.project)
		}
	}
	summary := quantity(len(panes), "pane") + "  ·  " + quantity(total, "agent")
	if r.kind == session {
		summary = quantity(len(windows), "window") + "  ·  " + summary
	}
	add(summary, lavender, true)
	if r.kind == window {
		lines = append(lines, m.windowMap(r, w, h)...)
		for _, p := range panes {
			marker := "  "
			if p.focused {
				marker = "● "
			}
			add(marker+p.number+"  "+first(p.label, p.command)+"  "+first(p.task, p.activity), text, p.focused)
		}
		return lines
	}
	if total > 0 {
		add(fmt.Sprintf("● %d working   ○ %d idle   ◆ %d waiting", working, idle, waiting), muted, false)
		size := min(28, w-12)
		n := (working*size + total/2) / total
		bar := paint("  "+strings.Repeat("━", n), sapphire, base, false)
		if n > 0 && !m.static && m.frame%8 < 4 {
			bar = paint("  "+strings.Repeat("━", n-1), sapphire, base, false) + paint("━", lavender, base, true)
		}
		lines = append(lines, fill(bar+paint(strings.Repeat("━", size-n), edge, base, false)+paint(fmt.Sprintf("  %d%%", working*100/total), sapphire, base, false), w, base))
	}
	if working > 0 {
		add("", text, false)
		add("Working now", sapphire, true)
		for _, p := range panes {
			if p.status() == "Working" {
				add(m.identity(p)+" · "+p.wname+"   "+first(p.task, p.activity), text, false)
			}
		}
	}
	if len(projects) > 0 {
		add("", text, false)
		add("Projects", green, true)
		for _, project := range projects {
			add(projectName(project), text, false)
		}
	}
	add("", text, false)
	add("Windows", mauve, true)
	cols := min(3, max(1, (w-4)/18))
	cell := (w - 4) / cols
	for i := 0; i < len(windows); i += cols {
		line := paint("  ", text, base, false)
		for _, p := range windows[i:min(i+cols, len(windows))] {
			fg := text
			if p.current {
				fg = sapphire
			}
			line += fill(paint(ansi.Truncate(p.index+" "+p.wname, cell-1, "…"), fg, base, p.current), cell, base)
		}
		lines = append(lines, fill(line, w, base))
	}
	return lines
}
