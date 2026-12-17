package main

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	mantle  = "#181825"
	crust   = "#11111b"
	surface = "#313244"
	blue    = "#89b4fa"
	text    = "#cdd6f4"
	muted   = "#a6adc8"
	green   = "#a6e3a1"
	peach   = "#fab387"
	red     = "#f38ba8"
	mauve   = "#cba6f7"
	edge    = "#585b70"
)

func paint(s, fg, bg string, bold bool) string {
	return l.NewStyle().Foreground(l.Color(fg)).Background(l.Color(bg)).Bold(bold).Render(s)
}

func fill(s string, w int, bg string) string {
	if w <= 0 {
		return ""
	}
	s = ansi.Truncate(s, w, "…")
	return s + paint(strings.Repeat(" ", max(0, w-l.Width(s))), text, bg, false)
}

func pair(a, b string, w int, bg string) string {
	if l.Width(b)+6 > w {
		return fill(a, w, bg)
	}
	return fill(a, w-l.Width(b), bg) + b
}

func first(xs ...string) string {
	for _, x := range xs {
		if x != "" {
			return x
		}
	}
	return ""
}

func hue(p pane) string {
	switch p.status() {
	case "Input required":
		return peach
	case "Blocked":
		return red
	case "Snoozed":
		return mauve
	case "Review":
		return mauve
	case "Done":
		return green
	case "Working":
		return blue
	}
	return muted
}

func (m *model) ageTone(p pane, base string) string {
	if p.waiting() && p.mark.updated > 0 {
		age := m.now.Unix() - p.mark.updated
		if age >= 900 {
			return red
		}
		if age >= 300 {
			return peach
		}
	}
	return base
}

func (m *model) timing(p pane, timing, stamp, tone, bg string, bold bool) string {
	if stamp != "" && strings.HasSuffix(timing, stamp) {
		return m.rowSearch(p).highlight(" "+strings.TrimSuffix(timing, stamp), tone, bg, bold, '#') + paint(stamp+" ", m.ageTone(p, muted), bg, bold)
	}
	return m.rowSearch(p).highlight(" "+timing+" ", tone, bg, bold, '#')
}

func (m *model) elapsed(at int64) string {
	if at <= 0 {
		return ""
	}
	d := max(int64(0), m.now.Unix()-at)
	if d < 60 {
		return fmt.Sprintf("%ds", d)
	}
	if d < 3600 {
		return fmt.Sprintf("%dm", d/60)
	}
	if d < 86400 {
		return fmt.Sprintf("%dh", d/3600)
	}
	return fmt.Sprintf("%dd", d/86400)
}

func wakeTime(at int64) string {
	return time.Unix(at, 0).Format("15:04")
}

func (p pane) requestReason() string {
	reason := strings.TrimSpace(readable(p.mark.reason))
	if p.state == "input" || p.state == "review" || p.state == "blocked" {
		for _, s := range []string{reason, p.activity, p.task} {
			if strings.HasSuffix(strings.TrimSpace(s), "?") {
				return strings.TrimSpace(s)
			}
		}
		if reason == "approval_required" {
			return "Approval requested"
		}
	}
	if p.state == "" || strings.EqualFold(reason, p.state) || strings.EqualFold(reason, p.status()) {
		return ""
	}
	return reason
}

func (m *model) cardText(p pane, width int) (string, string) {
	title := first(projectName(p.project), p.task, p.wname)
	note := first(p.task, p.activity)
	if m.tab == pending || m.tab == snoozed {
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
	if note != "" || height == 6 {
		lines = append(lines, mid(query.highlight(note, noteColor, bg, false), false))
	}
	lines = append(lines, cap("╰", "╯", m.icon("󰉋")+p.location(), stamp, muted))
	for len(lines) < height {
		lines = append(lines, fill("", w, mantle))
	}
	return lines
}

func (m *model) details(w, h int) []string {
	r := m.selected()
	var lines []string
	query := m.rowSearch(r.pane)
	add := func(s, c string, b bool) {
		lines = append(lines, fill(query.highlight("  "+s, c, mantle, b), w, mantle))
	}
	terminalLine := func(s, fg string) {
		lines = append(lines, fill(paint("  "+s, fg, mantle, false), w-2, mantle)+paint("  ", text, mantle, false))
	}
	if h >= 10 && !m.terminal {
		add("", text, false)
	}
	heading := func(s string) {
		color, icon := mauve, "󰋚"
		switch s {
		case "Directory":
			color, icon = peach, "󰉋"
		case "Git":
			color, icon = green, "󰊢"
		}
		if h >= 19 {
			add("", text, false)
		}
		label := "  " + m.icon(icon) + s + "  "
		rule := strings.Repeat("─", max(0, w-l.Width(label)-2))
		lines = append(lines, fill(paint(label, color, mantle, true)+paint(rule, edge, mantle, false), w, mantle))
	}
	wrap := func(s string, bold bool) {
		if s != "" {
			for _, line := range strings.Split(ansi.Hardwrap(s, w-4, true), "\n") {
				add(line, text, bold)
			}
		}
	}
	metadata := func(label, value string) {
		if value == "" {
			return
		}
		prefix := fmt.Sprintf("  %-10s", label)
		for _, part := range strings.Split(ansi.Hardwrap(value, max(1, w-14), true), "\n") {
			lines = append(lines, fill(paint(prefix, muted, mantle, false)+paint(part, text, mantle, false), w, mantle))
			prefix = "            "
		}
	}
	if r.key == "" {
		add("", text, false)
		add("No selection", muted, false)
	} else if m.terminal {
		for _, line := range strings.Split(first(m.capture, "Reading pane…"), "\n") {
			terminalLine(line, text)
		}
	} else if r.hasChildren() {
		lines = append(lines, m.workspaceDetails(r, w, h)...)
	} else {
		add(r.location(), muted, false)
		if m.tab == workspace && r.kind == leaf {
			lines = append(lines, m.windowMap(r, w, h)...)
		}
		reason := r.requestReason()
		if m.tab == recent || m.tab == overview && r.section == away {
			reason = ""
			add(r.history.timestamp(), muted, false)
			wrap(r.history.title(), true)
			if reason := r.history.detail(); reason != "" {
				wrap(reason, false)
			}
			heading("Current pane")
		}
		prominent := reason != "" && (r.state == "input" || r.state == "review" || r.state == "blocked")
		if prominent {
			lines = append(lines, questionLines(reason, w, hue(r.pane))...)
		}
		project := projectName(r.project)
		wrap(project, true)
		if r.task != project && (!prominent || r.task != reason) {
			wrap(r.task, true)
		}
		if r.activity != r.task && r.activity != project && (!prominent || r.activity != reason) {
			wrap(r.activity, project == "" && r.task == "")
		}
		if r.running && r.state != "" && r.started > 0 {
			add("Turn duration  "+m.elapsed(r.started), muted, false)
		}
		if m.tab == overview && r.section == completed && r.state == "" {
			summary := first(readable(r.clear.reason), r.clear.state)
			if summary == r.task || summary == r.activity || summary == reason {
				summary = r.clear.state
			}
			wrap(summary+" · Cleared "+m.elapsed(r.clear.at)+" ago", false)
		}
		if !prominent && reason != r.task && reason != r.activity {
			wrap(reason, false)
		}
		if r.path != "" {
			heading("Directory")
			wrap(shortPath(r.path), false)
		}
		if m.repo.root != "" {
			heading("Git")
			metadata("Worktree", m.repo.root)
			metadata("Branch", m.repo.branch)
			metadata("PR / CI", r.cachedPR)
		}
		events := r.events
		if m.tab == recent && (m.cur().input.Value() != "" || m.historyRange != 0) {
			events = nil
			for _, row := range m.list {
				if row.id == r.id {
					events = append(events, row.history)
				}
			}
		}
		if len(events) > 0 {
			label := "Timeline"
			more := len(events) > 3
			for _, e := range events {
				more = more || e.count > 1
			}
			if more {
				if m.expandedHistory {
					label += "   Ctrl-E collapse"
				} else {
					label += "   Ctrl-E expand"
				}
			}
			heading(label)
			if !m.expandedHistory {
				events = events[:min(3, len(events))]
			}
		}
		for i, e := range events {
			edge := "├─"
			if i == len(events)-1 {
				edge = "╰─"
			}
			label := e.label
			if e.count > 1 && !m.expandedHistory {
				label += fmt.Sprintf(" ×%d", e.count)
			}
			times := []int64{e.at}
			if m.expandedHistory {
				times = append(times, e.repeats...)
			}
			for j, at := range times {
				branch := edge
				if j < len(times)-1 {
					branch = "├─"
				}
				tone := hue(pane{state: e.kind})
				if strings.Contains(label, "cleared") || strings.HasPrefix(label, "Acknowledged") {
					tone = green
				}
				node := paint("  "+branch, edge, mantle, false) + paint("● ", tone, mantle, true)
				age := paint(fmt.Sprintf("%4s  ", m.elapsed(at)), muted, mantle, false)
				lines = append(lines, fill(node+age+query.highlight(label, text, mantle, false, '#'), w, mantle))
			}
		}
	}
	for len(lines) < h {
		add("", text, false)
	}
	return lines
}

func (m *model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	view.ReportFocus = true
	if m.w >= 32 && m.h >= 8 && !m.blurred && m.overlay != nil && m.overlay.key == "ctrl+k" {
		b := m.overlay.bounds(m.innerWidth(), m.bodyHeight())
		f := m.overlay.field(b)
		view.Cursor = tea.NewCursor(b.x+f.x+f.caret, m.bodyY()+b.y+b.searchRow())
	} else if m.w >= 32 && m.h >= 8 && m.searchFocused() {
		f := m.searchField(m.innerWidth())
		view.Cursor = tea.NewCursor(f.x+f.caret, m.searchY())
	}
	if view.Cursor != nil {
		if m.framed() {
			view.Cursor.X += 3
		}
		view.Cursor.Shape = tea.CursorBar
		view.Cursor.Blink = !m.static
		view.Cursor.Color = l.Color(lavender)
	}
	view.MouseMode = tea.MouseModeAllMotion
	return view
}
func (m *model) render() string {
	if m.w < 32 || m.h < 8 {
		return ansi.Truncate("Orbit · enlarge terminal", m.w, "")
	}
	if !m.ready {
		return "Loading workspace…"
	}
	if m.help {
		return m.renderHelp()
	}
	w, h := m.innerWidth(), m.bodyHeight()
	working, idle := m.stats()
	counts := m.counts()
	lines := m.banner(w, counts, working, idle)
	left := m.leftWidth()
	showPanel := m.preview && len(m.list) > 0
	if !showPanel {
		left = w
	}
	var body []string
	if left > 0 {
		cards := m.cardCount()
		cols := m.columns(left)
		for _, slot := range m.slots() {
			i := slot.index
			if m.tab == overview {
				if slot.heading {
					body = append(body, m.overviewHeading(i, left))
				}
				if m.list[i].folded {
					body = append(body, m.overviewHeading(i, left))
					continue
				}
				body = append(body, m.overviewLine(m.list[i], left, i == m.cur().index, cols))
				continue
			}
			if slot.heading {
				label := "Currently working"
				if cards == 0 && m.cur().input.Value() == "" {
					label = "All caught up · " + label
				}
				body = append(body, fill(paint("  "+label, blue, mantle, true), left, mantle))
			}
			r := m.list[i]
			on := i == m.cur().index
			if i >= cards {
				body = append(body, m.workingRow(r, left, on, cols))
			} else if m.tab == recent {
				body = append(body, m.historyLine(r, left, on, cols))
			} else if m.tab == workspace {
				body = append(body, m.tree(r, left, on, cols))
			} else {
				body = append(body, m.card(r, left, on, cols)...)
			}
		}
		if len(body) == 0 {
			msg := "No matching items · Ctrl-U clears search"
			if !m.ready {
				msg = "Loading workspace…"
			} else if m.cur().input.Value() == "" {
				msg = "No visible sessions"
				switch m.tab {
				case pending:
					msg = fmt.Sprintf("All caught up · %d working", working)
					if n := counts[snoozed]; n > 0 {
						msg += fmt.Sprintf(" · %d snoozed", n)
					}
					if left >= 61 {
						msg += " · Ctrl-T Agents"
					}
				case recent:
					msg = "No events in this range · F4 changes range"
				case snoozed:
					msg = "No reminders"
				case active:
					msg = "No tracked agents · Ctrl-A opens Workspace"
				}
			}
			body = m.emptyState(msg, left, h)
		}
	}
	for len(body) < h {
		body = append(body, fill("", left, mantle))
	}
	if showPanel {
		panelWidth := m.panelWidth()
		for i := range body {
			body[i] += fill("", m.gap(), mantle)
		}
		title := "Details"
		color := mauve
		r := m.selected()
		if r.hasChildren() && !m.terminal {
			title = m.identityTitle(r)
		} else if m.terminal {
			color = hue(r.pane)
			title = "Terminal · Live · Ctrl-F"
			if m.offset > 0 {
				title = "Terminal · Paused · Ctrl-F"
			}
		} else if r.key != "" && !r.hasChildren() {
			title = m.identity(r.pane)
			if m.tab == recent {
				title += "   History"
				color = hue(pane{state: r.history.kind})
			} else if r.claimed || r.running || r.state != "" {
				label, stamp, c := m.badge(r.pane)
				title += "   " + strings.TrimSpace(label+"  "+stamp)
				color = c
			}
		}
		title = " " + ansi.Truncate(title, panelWidth-6, "…") + " "
		tone := panelTone(color)
		body[0] += paint("╭─", tone, mantle, false) + m.roundedRow(paint(title, color, tint(color), true), tint(color), mantle) + paint(strings.Repeat("─", panelWidth-3-l.Width(title))+"╮", tone, mantle, false)
		rail := paint("│", tone, mantle, false)
		details := m.details(panelWidth, h-2)
		limit := len(details) - (h - 2)
		start := min(m.offset, limit)
		if m.terminal {
			start = limit - start
		}
		for i, line := range details[start : start+h-2] {
			right := rail
			if limit > 0 && i == start*(h-3)/limit {
				right = paint("┃", tone, mantle, false)
			}
			body[i+1] += rail + line + right
		}
		body[h-1] += m.panelBorder(panelWidth, h-2, start, len(details), tone)
	}
	if m.overlay != nil {
		m.overlay.render(body, w, m)
	}
	lines = append(lines, body...)
	hints := " Enter Jump   Tab View   ^L Compact   ^K Actions   ^P Preview   ^Y Terminal   ? Help"
	if w < 75 {
		hints = " ↵ Jump  Tab View  ^K Actions  ? Help"
	}
	if m.standalone {
		hints = strings.Replace(hints, "Tab View", "↑↓ Select", 1)
	}
	if left == 0 {
		hints = " ^P Back   ^Y Mode   ↑↓ Select   Enter Jump"
	}
	switch m.tab {
	case overview:
		if len(m.list) > 0 && m.list[m.cur().index].folded {
			hints = " Enter Expand   Tab View   ? Help"
		} else if m.canManageMarker() && m.selected().mark.until > 0 {
			hints = " Enter Jump   ^O Resume   ^G Ack   ^P Panel   ^K Actions   ? Help"
		} else if m.canManageMarker() {
			hints = " Enter Jump   ^G Ack   ^P Panel   ^K Actions   ? Help"
		} else if m.selected().kind == session && m.selected().key != "" {
			hints = " Enter Jump   → Workspace   ^P Panel   ^K Actions   ? Help"
		}
	case pending:
		hints = " ^T Agents   Tab View   ? Help"
		if m.canManageMarker() {
			hints = " Enter Jump   ↑↓ Move   ^G Ack   ^P Panel   ^K Actions   ? Help"
		} else if m.selected().key != "" {
			hints = " Enter Jump   ↑↓ Move   ^T Agents   ^P Panel   ^K Actions   ? Help"
		}
	case snoozed:
		hints = " Enter Jump   ^O Resume   ^G Ack   ^P Panel   ^K Actions   ? Help"
	}
	if m.compact {
		hints = strings.Replace(hints, "^L Compact", "^L Spacious", 1)
	}
	if m.saved != nil {
		hints = " Esc Back   ^Y Mode   PgUp Scroll   Enter Jump"
	}
	if m.overlay != nil {
		hints = " y Confirm   n / Esc Cancel"
		if m.overlay.editing() {
			hints = " Enter Save   ^U Clear   Esc Cancel"
		}
		if m.overlay.key == "ctrl+k" {
			hints = " ↑↓ Choose   Enter Run   ^U Clear   Esc Back"
		}
	}
	if m.notice != "" {
		hints = " " + m.notice
	}
	if n := len(m.queued); n > 0 && m.overlay == nil {
		secs := max(1, min(5, int(m.queued[n-1].due.Sub(m.now).Seconds()+0.99)))
		undo := fmt.Sprintf(" ^Z Undo ack (%ds)", secs)
		if !m.static && w >= 60 {
			steps := max(0, min(10, int(m.queued[n-1].due.Sub(m.now).Seconds()*2+0.99)))
			undo += " " + strings.Repeat("━", steps) + strings.Repeat("┄", 10-steps)
		}
		if n > 1 {
			undo += fmt.Sprintf(" · %d queued", n)
		}
		hints = undo + "  " + hints
	}
	if m.busy {
		hints = " Updating…"
	}
	if m.prompt != nil {
		hints = " Snooze  1:5m  2:15m  3:30m  4:1h  Esc Cancel"
	}
	if m.err != nil {
		hints = " Refresh failed · jump disabled · retrying"
		if len(m.queued) > 0 {
			hints = " Refresh failed · acks paused · exit cancels queued acks"
		}
	}
	return m.finish(lines, hints)
}

type dialogBounds struct{ x, y, width, height, first, start int }

func (d *dialog) bounds(w, h int) dialogBounds {
	width := min(68, w-2)
	n, start := min(h, 6), 3
	if d.key == "ctrl+k" {
		if h < 5 {
			start = 1
		}
		count := len(d.all)
		if count > 1 && count+4+d.headingCount() <= h {
			count += d.headingCount()
		}
		n = min(h, max(6, start+count+1))
	}
	return dialogBounds{(w - width) / 2, (h - n) / 2, width, n, max(0, d.index-max(1, n-start-1)+1), start}
}

func (d *dialog) render(body []string, w int, m *model) {
	box := d.bounds(w, len(body))
	width, n := box.width, box.height
	color := mauve
	if d.key == "ctrl+x" || d.key == "ctrl+d" {
		color = red
	}
	panel := make([]string, n)
	line := func(i int, s string) { panel[i] = s }
	line(0, paint("╭"+strings.Repeat("─", width-2)+"╮", color, crust, false))
	line(n-1, paint("╰"+strings.Repeat("─", width-2)+"╯", color, crust, false))
	rail := paint("│", color, crust, false)
	if d.key == "ctrl+k" && n < 5 {
		line(0, rail+d.paletteLine(0, box, m)+rail)
	}
	for i := 1; i < n-1; i++ {
		if d.key == "ctrl+k" {
			line(i, rail+d.paletteLine(i, box, m)+rail)
			continue
		}
		fg, bg := text, crust
		s := ""
		switch i {
		case 1:
			s = d.title()
			fg = color
		case 2:
			s = d.target.actionTarget(d.key).displayName()
			fg = muted
		default:
			if i == 3 && d.editing() {
				s = "› " + d.input + "▏"
				bg = surface
			} else if i == 4 || i == 3 && !d.editing() {
				s = d.target.scopeText(d.key)
				fg = muted
			}
		}
		row := fill(paint(" "+s, fg, bg, i == 1), width-2, bg)
		if bg != crust {
			row = m.roundedRow(fill(paint(" "+s, fg, bg, bg == blue), width-4, bg), bg, crust)
		}
		line(i, rail+row+rail)
	}

	backdrop := paint(ansi.Strip(strings.Join(body, "\n")), edge, crust, false)
	layers := l.NewCompositor(l.NewLayer(backdrop))
	layers.AddLayers(l.NewLayer(strings.Join(panel, "\n")).X(box.x).Y(box.y).Z(1))
	copy(body, strings.Split(layers.Render(), "\n"))
}
