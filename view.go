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
	base    = "#1e1e2e"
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

func (m *model) card(r row, w int, on bool) []string {
	p := r.pane
	status, stamp, accent := m.badge(p)
	bg, rail := base, edge
	if r.key == m.hoverKey {
		bg, rail = tint(blue), sapphire
	}
	title := first(projectName(p.project), p.task, p.wname)
	note := first(p.task, p.activity)
	if m.tab == recent {
		status, stamp, accent = "✓ Cleared · "+p.clear.state, m.elapsed(p.clear.at), muted
		note = first(readable(p.clear.reason), p.clear.state)
	} else if m.tab == pending || m.tab == snoozed {
		note = first(p.requestReason(), note)
	}
	if note == title {
		note = p.activity
		if note == title {
			note = ""
		}
	}
	if on {
		bg, rail = tint(accent), accent
	}
	height := m.rowHeight()
	if height == 1 {
		if reason := p.requestReason(); m.tab == pending && reason != "" && reason != title {
			title = reason + " · " + title
		}
		return []string{pair(m.highlight(" "+p.agent+"  "+title, text, bg, on), paint(" "+status+" "+stamp+" ", accent, bg, false), w, bg)}
	}
	border := func(s string) string { return paint(s, rail, bg, false) }
	// Reserve the rail even when unselected so moving never shifts text.
	stripe := paint(" ", base, base, false)
	if on {
		color := sapphire
		if m.tab == pending && m.pulsing(p) {
			color = accent
		}
		stripe = paint("▌", color, base, true)
	}
	w--
	cap := func(a, b, left, right, fg string) string {
		right = ansi.Truncate(right, w-13, "…")
		if a == "╭" {
			chip := tint(accent)
			ink := accent
			if on {
				chip, ink = accent, crust
			}
			right = m.pill(right, ink, chip, bg) + border("─")
		} else if right != "" {
			right = paint(" "+right+" ", muted, bg, false)
		}
		left = " " + ansi.Truncate(left, w-l.Width(right)-6, "…") + " "
		inner := paint(left, fg, bg, a == "╭") + border(strings.Repeat("─", w-l.Width(left)-l.Width(right)-4)) + right
		if on && !m.plain {
			inner = m.roundedRow(inner, bg, base)
		} else {
			inner = border("─") + inner + border("─")
		}
		return stripe + paint(a, rail, base, false) + inner + paint(b, rail, base, false)
	}
	mid := func(s, fg string, bold bool) string {
		return stripe + border("│") + fill(m.highlight("  "+s, fg, bg, bold), w-2, bg) + border("│")
	}
	identity, fg := m.identity(p), text
	switch p.agent {
	case "Codex":
		fg = blue
	case "Claude":
		fg = peach
	}
	if p.favorite {
		identity = "★ " + identity
	}
	lines := []string{cap("╭", "╮", identity, status, fg)}
	if height == 6 {
		lines = append(lines, mid("", text, false))
	}
	titleLine := mid(title, text, true)
	if key := ticketKey.FindString(title); m.cur().query == "" && key != "" && l.Width(title) <= w-4 {
		titleLine = stripe + border("│") + fill(paint("  "+key, blue, bg, true)+paint(strings.TrimPrefix(title, key), text, bg, true), w-2, bg) + border("│")
	}
	noteColor := muted
	if m.tab == pending && note != "" && note == p.requestReason() && p.state != "done" {
		noteColor = accent
	}
	lines = append(lines, titleLine, mid(note, noteColor, false))
	lines = append(lines, cap("╰", "╯", m.icon("󰉋")+p.location(), stamp, muted))
	if height > 4 {
		lines = append(lines, fill("", w+1, base))
	}
	return lines
}

func (m *model) details(w, h int) []string {
	r := m.selected()
	var lines []string
	add := func(s, c string, b bool) { lines = append(lines, fill(paint("  "+s, c, base, b), w, base)) }
	terminalLine := func(s string, fg string, cap bool) {
		pad := paint(" ", text, base, false)
		inner := fill(paint(s, fg, mantle, false), w-4, mantle)
		inset := paint(" ", text, mantle, false)
		row := inset + inner + inset
		if cap {
			row = m.roundedRow(inner, mantle, base)
		}
		lines = append(lines, pad+row+pad)
	}
	if h >= 10 && !m.terminal {
		add("", text, false)
	}
	heading := func(s string) {
		color, icon := mauve, "󰋚"
		switch s {
		case "Terminal · Ctrl-F":
			color, icon = blue, "󰄬"
		case "Directory":
			color, icon = peach, "󰉋"
		case "Git & directory":
			color, icon = green, "󰊢"
		}
		add("", text, false)
		add(m.icon(icon)+s+"  ─────", color, true)
	}
	wrap := func(s string) {
		if s != "" {
			for _, line := range strings.Split(ansi.Hardwrap(s, w-4, true), "\n") {
				add(line, text, false)
			}
		}
	}
	if r.key == "" {
		add("", text, false)
		add("No selection", muted, false)
	} else if m.terminal {
		for _, line := range strings.Split(first(m.capture, "Reading pane…"), "\n") {
			terminalLine(line, text, false)
		}
	} else if r.hasChildren() {
		lines = append(lines, m.workspaceDetails(r, w, h)...)
	} else {
		add(r.location(), muted, false)
		if m.tab == workspace && r.kind == leaf {
			lines = append(lines, m.windowMap(r, w, h)...)
		}
		if r.running && r.state != "" && r.started > 0 {
			add("Turn duration  "+m.elapsed(r.started), muted, false)
		}
		if m.tab == recent {
			add("Cleared "+m.elapsed(r.clear.at)+" ago · "+r.clear.state, muted, true)
			wrap(readable(r.clear.reason))
		}
		reason := r.requestReason()
		prominent := m.tab == pending && reason != "" && r.state != "done"
		if prominent {
			lines = append(lines, questionLines(reason, w, hue(r.pane))...)
		}
		wrap(projectName(r.project))
		if !prominent || r.task != reason {
			wrap(r.task)
		}
		if r.activity != r.task && (!prominent || r.activity != reason) {
			wrap(r.activity)
		}
		if !prominent && reason != r.task && reason != r.activity {
			wrap(reason)
		}
		if len(r.events) > 0 {
			label := "Timeline"
			for _, e := range r.events {
				if e.count > 1 {
					label += "   Ctrl-E "
					if m.expandedHistory {
						label += "collapse"
					} else {
						label += "expand"
					}
					break
				}
			}
			heading(label)
		}
		for i, e := range r.events {
			edge := "├─"
			if i == len(r.events)-1 {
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
				node := paint("  "+branch, edge, base, false) + paint("● ", tone, base, true)
				age := paint(fmt.Sprintf("%4s  ", m.elapsed(at)), muted, base, false)
				lines = append(lines, fill(node+age+paint(label, text, base, false), w, base))
			}
		}
		if r.path != "" || m.repo.root != "" || r.cachedPR != "" {
			heading("Git & directory")
			chip := func(icon, value, fg, bg string) {
				if value == "" {
					return
				}
				badge := m.pill(m.icon(icon)+value, fg, bg, base)
				if l.Width(badge) > w-4 {
					wrap(value)
					return
				}
				lines = append(lines, fill(paint("  ", text, base, false)+badge, w, base))
			}
			if m.repo.root != "" {
				chip("", m.repo.root+"  ·  "+m.repo.branch, green, tint(green))
			}
			chip("󰉋", shortPath(r.path), lavender, surface)
			if r.cachedPR != "" {
				wrap("PR / CI   " + r.cachedPR)
			}
		}
		if !m.noSnippet && m.capture != "" && h-len(lines) >= 4 {
			heading("Terminal · Ctrl-F")
			tail := strings.Split(m.capture, "\n")
			tail = tail[max(0, len(tail)-min(4, h-len(lines))):]
			for i, line := range tail {
				terminalLine(line, muted, i == 0 || i == len(tail)-1)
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
	view.MouseMode = tea.MouseModeAllMotion
	return view
}
func (m *model) render() string {
	if m.w < 32 || m.h < 8 {
		return ansi.Truncate("Orbit · enlarge terminal", m.w, "")
	}
	w, h := m.innerWidth(), m.bodyHeight()
	a := agents(m.ps)
	working, idle := 0, 0
	for _, r := range a {
		switch r.status() {
		case "Working":
			working++
		case "Idle":
			idle++
		}
	}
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
		for _, slot := range m.slots() {
			i := slot.index
			if slot.heading {
				label := "Currently working"
				if cards == 0 && m.cur().query == "" {
					label = "All caught up · " + label
				}
				body = append(body, fill(paint("  "+label, blue, base, true), left, base))
			}
			r := m.list[i]
			on := i == m.cur().index
			if i >= cards {
				body = append(body, m.workingRow(r, left, on))
			} else if m.tab == 0 {
				body = append(body, m.tree(r, left, on))
			} else {
				body = append(body, m.card(r, left, on)...)
			}
		}
		if len(body) == 0 {
			msg := "No matching items · Ctrl-U clears search"
			if !m.ready {
				msg = "Loading workspace…"
			} else if m.cur().query == "" {
				msg = "No visible sessions"
				switch m.tab {
				case pending:
					msg = fmt.Sprintf("All caught up · %d working · %d snoozed", working, counts[snoozed])
					if left >= 61 {
						msg += " · Ctrl-T Active"
					}
				case recent:
					msg = "No cleared requests in open panes"
				case snoozed:
					msg = "No reminders · Ctrl-S snoozes a pending request"
				case active:
					msg = "No tracked agents · Ctrl-A opens Workspace"
				}
			}
			body = m.emptyState(msg, left, h)
		}
	}
	for len(body) < h {
		body = append(body, fill("", left, base))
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
			title = "Terminal · Ctrl-F"
		} else if r.key != "" && !r.hasChildren() {
			title = m.identity(r.pane)
			if r.claimed || r.running || r.state != "" {
				label, stamp, c := m.badge(r.pane)
				title += "   " + strings.TrimSpace(label+"  "+stamp)
				color = c
			}
		}
		title = " " + ansi.Truncate(title, panelWidth-6, "…") + " "
		tone := panelTone(color)
		body[0] += paint("╭─", tone, mantle, false) + m.roundedRow(paint(title, color, base, true), base, mantle) + paint(strings.Repeat("─", panelWidth-3-l.Width(title))+"╮", tone, mantle, false)
		rail := paint("│", tone, base, false)
		details := m.details(panelWidth, h-2)
		limit := len(details) - (h - 2)
		start := min(m.offset, limit)
		if m.terminal {
			start = limit - start
		}
		for i, line := range details[start : start+h-2] {
			right := rail
			if limit > 0 && i == start*(h-3)/limit {
				right = paint("┃", tone, base, false)
			}
			body[i+1] += rail + line + right
		}
		body[h-1] += m.panelBorder(panelWidth, h-2, start, len(details), tone)
	}
	if m.help {
		keys := []string{"Orbit  /  Keys", "↑ ↓  Select    Enter  Jump", "← →  Collapse / expand", "Tab or Ctrl-A  Switch view", "Ctrl-K  Action palette", "Ctrl-L  Compact rows", "Ctrl-→  Complete search", "Ctrl-N  New / split", "Ctrl-R  Rename", "Ctrl-D  Detach all clients", "Ctrl-X  Kill selected target", "Alt-1…5  Select view", "Space  Expand details", "Ctrl-F  Full terminal", "Ctrl-T  Active", "Ctrl-G  Acknowledge", "Ctrl-Z  Undo acknowledgement", "Ctrl-E  Toggle timeline repeats", "Ctrl-S  Snooze", "Ctrl-O  Resume", "Ctrl-U  Clear query", "Ctrl-P or F2  Preview", "Ctrl-Y  Terminal / details", "PgUp / PgDn  Scroll details", "Esc  Close   ·   Ctrl-C  Quit"}
		for i := range body {
			v := ""
			if i < len(keys) {
				v = keys[i]
			}
			body[i] = fill(paint("  "+v, text, crust, i == 0), w, crust)
		}
	}
	if m.overlay != nil {
		m.overlay.render(body, w, m)
	}
	lines = append(lines, body...)
	hints := " Enter Jump   Tab View   ^L Compact   ^K Actions   ^P Preview   ^Y Terminal   ? Help"
	if w < 75 {
		hints = " ↵ Jump  Tab View  ^K Actions  ? Help"
	}
	if left == 0 {
		hints = " ^P Back   ^Y Mode   ↑↓ Select   Enter Jump"
	}
	switch m.tab {
	case pending:
		hints = " ^T Active   Tab View   ? Help"
		if m.canManageMarker() {
			hints = " Enter Jump   ↑↓ Move   ^G Ack   ^S Snooze   ^P Panel   ^K Actions   ? Help"
		} else if m.selected().key != "" {
			hints = " Enter Jump   ↑↓ Move   ^T Active   ^P Panel   ^K Actions   ? Help"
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
			hints = " ↑↓ Choose   Enter Run   Esc Back"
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
	if m.help {
		hints = " Press any key to return"
	}
	if m.err != nil {
		hints = " Refresh failed · jump disabled · retrying"
	}
	return m.finish(lines, hints)
}

type dialogBounds struct{ x, y, width, height, first int }

func (d *dialog) bounds(w, h int) dialogBounds {
	width := min(68, w-2)
	n := min(h, max(6, 4+len(d.options)))
	return dialogBounds{(w - width) / 2, (h - n) / 2, width, n, max(0, d.index-max(1, n-4)+1)}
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
	for i := 1; i < n-1; i++ {
		fg, bg := text, crust
		s := ""
		switch i {
		case 1:
			s = d.title()
			fg = color
		case 2:
			s = d.target.description()
			fg = muted
		default:
			if len(d.options) > 0 {
				j := box.first + i - 3
				if j < len(d.options) {
					item := d.options[j]
					s = item.title
					if strings.HasPrefix(item.key, "ctrl+") {
						s += "  " + strings.ToUpper(strings.Replace(item.key, "ctrl+", "^", 1))
					}
					if d.hover == j+1 {
						fg, bg = lavender, surface
					}
					if j == d.index {
						fg = crust
						bg = blue
						s = "› " + s
					}
				}
			} else if i == 3 && d.editing() {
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
	if box.x >= 2 && len(body) > 1 {
		rows := min(n, len(body)-box.y-1)
		shadow := l.NewStyle().Background(l.Color("#0b0b12")).Width(width).Height(rows).Render("")
		layers.AddLayers(l.NewLayer(shadow).X(box.x + 2).Y(box.y + 1).Z(1))
	}
	layers.AddLayers(l.NewLayer(strings.Join(panel, "\n")).X(box.x).Y(box.y).Z(2))
	copy(body, strings.Split(layers.Render(), "\n"))
}
