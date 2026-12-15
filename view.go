package main

import (
	"fmt"
	"strings"
	"time"

	l "github.com/charmbracelet/lipgloss"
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

func (m *model) tree(r row, w int, selected bool) string {
	bg, fg := base, text
	if selected {
		bg = surface
		fg = blue
	}
	arrow := "▾"
	if m.closed[r.key] && m.cur().query == "" {
		arrow = "▸"
	}
	left, right := "", ""
	switch r.kind {
	case session:
		left = " " + arrow + "  " + r.sname
		right = fmt.Sprintf("%d windows", r.count)
		if r.count == 1 {
			right = "1 window"
		}
	case window:
		if r.single {
			arrow = "─"
		}
		left = "   " + arrow + "  " + r.index + "  " + r.wname
		if !r.single {
			right = fmt.Sprintf("%d panes", r.count)
		}
	case leaf:
		branch := "├─"
		if r.last {
			branch = "╰─"
		}
		left = "      " + branch + " " + r.number + "  " + first(r.label, r.command)
	}
	color := muted
	if !r.hasChildren() {
		if r.running || r.claimed || r.state != "" {
			right = r.agent + " · " + r.status()
			color = hue(r.pane)
		} else if r.single {
			right = first(r.label, r.command)
		}
	}
	return pair(paint(left, fg, bg, selected || r.kind == session), paint(right+"  ", color, bg, false), w, bg)
}

func (p pane) requestReason() string {
	reason := strings.TrimSpace(readable(p.mark.reason))
	if p.state == "" || strings.EqualFold(reason, p.state) || strings.EqualFold(reason, p.status()) {
		return ""
	}
	return reason
}

func (m *model) card(r row, w int, on bool) []string {
	p := r.pane
	status, stamp, accent := m.badge(p)
	bg, rail := base, edge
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
	}
	if on {
		bg, rail = surface, accent
		switch accent {
		case green:
			bg = "#293836"
		case peach:
			bg = "#3c3032"
		case red:
			bg = "#402c3a"
		case blue:
			bg = "#293654"
		case mauve:
			bg = "#38304c"
		}
	}
	height := m.rowHeight()
	if height == 1 {
		return []string{pair(paint(" "+p.agent+"  "+title, text, bg, on), paint(" "+status+" "+stamp+" ", accent, bg, false), w, bg)}
	}
	border := func(s string) string { return paint(s, rail, bg, false) }
	cap := func(a, b, left, right, fg string) string {
		if right != "" {
			right = " " + right + " "
		}
		right = ansi.Truncate(right, w-10, "…")
		left = " " + ansi.Truncate(left, w-l.Width(right)-6, "…") + " "
		stampColor := accent
		if a == "╰" {
			stampColor = muted
		}
		return border(a+"─") + paint(left, fg, bg, a == "╭") + border(strings.Repeat("─", w-l.Width(left)-l.Width(right)-4)) + paint(right, stampColor, bg, a == "╭") + border("─"+b)
	}
	mid := func(s, fg string, bold bool) string {
		return border("│") + fill(paint("  "+s, fg, bg, bold), w-2, bg) + border("│")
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
	if key := ticketKey.FindString(title); key != "" && l.Width(title) <= w-4 {
		titleLine = border("│") + fill(paint("  "+key, blue, bg, true)+paint(strings.TrimPrefix(title, key), text, bg, true), w-2, bg) + border("│")
	}
	lines = append(lines, titleLine, mid(note, muted, false))
	lines = append(lines, cap("╰", "╯", m.icon("󰉋")+p.location(), stamp, muted))
	if height > 4 {
		lines = append(lines, fill("", w, base))
	}
	return lines
}

func (m *model) details(w, h int) []string {
	r := m.selected()
	var lines []string
	add := func(s, c string, b bool) { lines = append(lines, fill(paint("  "+s, c, crust, b), w, crust)) }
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
			add(line, text, false)
		}
	} else if r.hasChildren() {
		title := r.sname
		if r.kind == window {
			title += " / " + r.wname
		}
		heading(title)
		prev := ""
		for _, p := range m.ps {
			if p.session != r.session || r.kind == window && p.window != r.window {
				continue
			}
			if p.window != prev {
				add("", text, false)
				add(p.index+"  "+p.wname, blue, true)
				prev = p.window
			}
			line := "  " + p.number + "  " + first(p.label, p.command)
			if p.claimed || p.running || p.state != "" {
				line += "  ·  " + p.status()
			}
			add(line, muted, false)
		}
	} else {
		add(r.location(), muted, false)
		if r.running && r.state != "" && r.started > 0 {
			add("Turn duration  "+m.elapsed(r.started), muted, false)
		}
		if m.tab == recent {
			add("Cleared "+m.elapsed(r.clear.at)+" ago · "+r.clear.state, muted, true)
			wrap(readable(r.clear.reason))
		}
		wrap(projectName(r.project))
		wrap(r.task)
		if r.activity != r.task {
			wrap(r.activity)
		}
		if reason := r.requestReason(); reason != r.task && reason != r.activity {
			wrap(reason)
		}
		if len(r.events) > 0 {
			heading("Timeline")
		}
		for i, e := range r.events {
			edge := "├─"
			if i == len(r.events)-1 {
				edge = "╰─"
			}
			label := e.label
			if e.count > 1 {
				label += fmt.Sprintf(" ×%d", e.count)
			}
			add(fmt.Sprintf("%s %4s  %s", edge, m.elapsed(e.at), label), hue(pane{state: e.kind}), false)
		}
		if r.path != "" || m.repo.root != "" || r.cachedPR != "" {
			heading("Git & directory")
			if m.repo.root != "" {
				wrap(m.repo.root + "  ·  " + m.repo.branch)
			}
			wrap(shortPath(r.path))
			if r.cachedPR != "" {
				wrap("PR / CI   " + r.cachedPR)
			}
		}
		if !m.noSnippet && m.capture != "" && h-len(lines) >= 4 {
			heading("Terminal · Ctrl-F")
			tail := strings.Split(m.capture, "\n")
			for _, line := range tail[max(0, len(tail)-min(4, h-len(lines))):] {
				add(line, muted, false)
			}
		}
	}
	for len(lines) < h {
		add("", text, false)
	}
	return lines
}

func (m *model) View() string {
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
	counts := [tabCount]int{0, len(inboxRows(m.ps, pending)), len(a), len(inboxRows(m.ps, snoozed)), len(inboxRows(m.ps, recent))}
	lines := m.banner(w, counts, working, idle)
	left := m.leftWidth()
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
			if m.framed() {
				for i := 0; i < h/3; i++ {
					body = append(body, fill("", left, base))
				}
				body = append(body, fill(paint("   ·  ✦  ◉  ✦  ·", mauve, base, false), left, base))
			}
			body = append(body, fill(paint("  "+msg, muted, base, false), left, base))
		}
	}
	for len(body) < h {
		body = append(body, fill("", left, base))
	}
	if m.preview {
		panelWidth := m.panelWidth()
		for i := range body {
			body[i] += fill("", m.gap(), mantle)
		}
		title := "Details"
		color := mauve
		r := m.selected()
		if m.terminal {
			title = "Terminal · Ctrl-F"
		} else if r.key != "" && !r.hasChildren() {
			title = m.identity(r.pane)
			if r.claimed || r.running || r.state != "" {
				label, stamp, c := m.badge(r.pane)
				title += "   " + strings.TrimSpace(label+"  "+stamp)
				color = c
			}
		}
		title = " " + ansi.Truncate(title, panelWidth-4, "…") + " "
		body[0] += paint("╭─"+title+strings.Repeat("─", panelWidth-1-l.Width(title))+"╮", color, crust, true)
		rail := paint("│", edge, crust, false)
		details := m.details(panelWidth, h-2)
		limit := len(details) - (h - 2)
		start := min(m.offset, limit)
		if m.terminal {
			start = limit - start
		}
		for i, line := range details[start : start+h-2] {
			body[i+1] += rail + line + rail
		}
		body[h-1] += m.panelBorder(panelWidth, h-2, start, len(details))
	}
	if m.help {
		keys := []string{"Orbit  /  Keys", "↑ ↓  Select    Enter  Jump", "← →  Collapse / expand", "Tab or Ctrl-A  Switch view", "Ctrl-K  Action palette", "Ctrl-N  New / split", "Ctrl-R  Rename", "Ctrl-D  Detach all clients", "Ctrl-X  Kill selected target", "Alt-1…5  Select view", "Space  Expand details", "Ctrl-F  Full terminal", "Ctrl-T  Active", "Ctrl-G  Acknowledge", "Ctrl-S  Snooze", "Ctrl-O  Resume", "Ctrl-U  Clear query", "Ctrl-P or F2  Preview", "Ctrl-Y  Terminal / details", "PgUp / PgDn  Scroll details", "Esc  Close   ·   Ctrl-C  Quit"}
		for i := range body {
			v := ""
			if i < len(keys) {
				v = keys[i]
			}
			body[i] = fill(paint("  "+v, text, crust, i == 0), w, crust)
		}
	}
	if m.overlay != nil {
		m.overlay.render(body, w)
	}
	lines = append(lines, body...)
	hints := " Enter Jump   Tab View   ^K Actions   ^P Preview   ^Y Terminal   ? Help"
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

func (d *dialog) render(body []string, w int) {
	width := min(68, w-2)
	n := min(len(body), max(6, 4+len(d.options)))
	y := (len(body) - n) / 2
	margin := (w - width) / 2
	color := mauve
	if d.key == "ctrl+x" || d.key == "ctrl+d" {
		color = red
	}
	line := func(i int, s string) {
		body[y+i] = fill("", margin, mantle) + s + fill("", w-margin-width, mantle)
	}
	for i := range body {
		body[i] = fill("", w, mantle)
	}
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
				capacity := n - 4
				j := max(0, d.index-capacity+1) + i - 3
				if j < len(d.options) {
					item := d.options[j]
					s = item.title
					if strings.HasPrefix(item.key, "ctrl+") {
						s += "  " + strings.ToUpper(strings.Replace(item.key, "ctrl+", "^", 1))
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
		line(i, rail+fill(paint(" "+s, fg, bg, i == 1), width-2, bg)+rail)
	}
}
