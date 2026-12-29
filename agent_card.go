package main

import (
	"strings"

	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *model) cardText(p pane, width int) (string, string) {
	title := first(projectName(p.project), p.task, p.wname)
	note := first(p.task, p.activity)
	if m.tab == pending {
		note = first(p.requestReason(), note)
	}
	if note == title {
		note = p.activity
		if note == title {
			note = ""
		}
	}
	if width > 0 && note == "" && l.Width(title) > width {
		title, note, _ = strings.Cut(ansi.Wrap(title, width, ""), "\n")
		note = strings.ReplaceAll(note, "\n", " ")
	}
	return title, note
}

func (m *model) card(r row, w int, on bool, cols listColumns) []string {
	p := r.pane
	query := m.rowSearch(p)
	status, stamp, accent := m.badge(p)
	bg, rail := m.rowBackground(r), edge
	if r.key == m.hoverKey {
		bg, rail = tint(blue), sapphire
	}
	height := m.rowHeight()
	width := w - 7
	if height == 1 {
		width = 0
	}
	title, note := m.cardText(p, width)

	if on {
		bg, rail = tint(accent), accent
		if accent == muted {
			bg, rail = tint(blue), lavender
		}
	}
	if height == 1 {
		if reason := p.requestReason(); m.tab == pending && reason != "" && reason != title {
			title = reason + " · " + title
		}
		return []string{pair(query.highlight(" "+padded(p.agent, cols.agent)+"  ", text, bg, on, '@')+query.highlight(title, text, bg, on), m.timing(p, cols.timing(status, stamp, w), stamp, accent, bg, false), w, bg)}
	}
	// Draw one outline on the popup surface. Keep all content inside its rails.
	border := func(s string) string { return paint(s, rail, mantle, false) }
	cap := func(a, b, left, right, fg string) string {
		top := a == "╭"
		if right != "" {
			right = " " + ansi.Truncate(right, w-12, "…") + " "
		}
		left = " " + ansi.Truncate(left, w-l.Width(right)-6, "…") + " "
		rule := strings.Repeat("─", w-l.Width(left)-l.Width(right)-4)
		ink := m.ageTone(p, muted)
		if top {
			ink = accent
		}
		field := byte('/')
		if top {
			field = '@'
		}
		return border(a+"─") + query.highlight(left, fg, mantle, top, field) + border(rule) + query.highlight(right, ink, mantle, top, '#') + border("─"+b)
	}
	mid := func(content string, selected bool) string {
		marker := "   "
		if selected {
			marker = " › "
		}
		return border("│") + paint(marker, rail, bg, true) + fill(content, width, bg) + paint("  ", text, bg, false) + border("│")
	}
	identity, fg := m.identity(p), text
	switch p.agent {
	case "Codex":
		fg = blue
	case "Claude":
		fg = peach
	}
	if p.favorite {
		identity = m.symbol("★") + " " + identity
	}
	lines := []string{cap("╭", "╮", identity, status, fg)}
	if height == 6 {
		lines = append(lines, mid("", false))
	}
	content := query.highlight(title, text, bg, true)
	if key := ticketKey.FindString(title); m.cur().input.Value() == "" && key != "" && strings.HasPrefix(title, key) {
		content = paint(key, blue, bg, true) + paint(strings.TrimPrefix(title, key), text, bg, true)
	}
	lines = append(lines, mid(content, on))
	noteColor := muted
	if m.tab == pending && note != "" && note == p.requestReason() && p.state != "done" {
		noteColor = accent
	}
	if note != "" || height >= 5 {
		lines = append(lines, mid(query.highlight(note, noteColor, bg, false), false))
	}
	room := w - 6
	if stamp != "" {
		room -= l.Width(stamp) + 2
	}
	location := m.previewLocation(p, room)
	lines = append(lines, cap("╰", "╯", location, stamp, muted))
	for len(lines) < height {
		lines = append(lines, fill("", w, mantle))
	}
	return lines
}
