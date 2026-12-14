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

func elapsed(at int64) string {
	if at <= 0 {
		return ""
	}
	d := max(int64(0), time.Now().Unix()-at)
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

func age(p pane) string {
	if !p.running || p.started <= 0 {
		return ""
	}
	d := max(int64(0), time.Now().Unix()-p.started)
	if d < 60 {
		return fmt.Sprintf(" %ds", d)
	}
	if d < 3600 {
		return fmt.Sprintf(" %dm", d/60)
	}
	return fmt.Sprintf(" %dh", d/3600)
}

func (m *model) bodyHeight() int { return max(1, m.h-5) }

func (m *model) rowHeight() int {
	if m.tab != workspace && m.w >= 80 && m.h >= 14 {
		return 4
	}
	return 1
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

func (m *model) card(r row, w int, on bool) []string {
	p := r.pane
	bg := base
	accent := hue(p)
	if on {
		bg = surface
	}
	status := "● " + p.status() + age(p)
	title := first(p.project, p.task, p.wname)
	note := first(p.task, p.activity)
	switch m.tab {
	case pending:
		status = "● " + p.status() + "  " + elapsed(p.mark.updated)
		note = first(readable(p.mark.reason), note)
	case snoozed:
		status = "◷ Until " + wakeTime(p.mark.until)
		note = first(readable(p.mark.reason), note)
	case recent:
		accent = muted
		status = "✓ Cleared · " + p.clear.state + "  " + elapsed(p.clear.at)
		note = first(readable(p.clear.reason), p.clear.state)
	}
	if title == note {
		note = p.location()
	} else if note == "" {
		note = p.command
	}
	if m.rowHeight() == 1 {
		return []string{pair(paint(" "+p.agent+"  "+title, text, bg, on), paint(status+" ", accent, bg, false), w, bg)}
	}
	name := paint(" "+p.agent+" ", text, bg, true)
	badge := paint(" "+status+" ", accent, bg, true)
	top := pair(name, badge, w, bg)
	bottom := fill(paint(" "+p.location(), muted, bg, false), w, bg)
	if on {
		border := func(s string) string { return paint(s, accent, bg, false) }
		top = border("╭─") + name + border(strings.Repeat("─", max(0, w-l.Width(name)-l.Width(badge)-4))) + badge + border("─╮")
		loc := paint(" "+ansi.Truncate(p.location(), w-6, "…")+" ", muted, bg, false)
		bottom = border("╰─") + loc + border(strings.Repeat("─", max(0, w-l.Width(loc)-3))+"╯")
	}
	mid := func(s, fg string, bold bool) string {
		bar := " "
		if on {
			bar = "│"
		}
		return paint(bar, accent, bg, false) + fill(paint(" "+s, fg, bg, bold), w-2, bg) + paint(bar, accent, bg, false)
	}
	return []string{fill(top, w, bg), mid(title, text, true), mid(note, muted, false), bottom}
}

func (m *model) details(w, h int) []string {
	r := m.selected()
	var lines []string
	add := func(s, c string, b bool) { lines = append(lines, fill(paint("  "+s, c, crust, b), w, crust)) }
	heading := func(s string) { add("", text, false); add(s+"  ─────", mauve, true) }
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
		add("", text, false)
		capture := strings.Split(first(m.capture, "Reading pane…"), "\n")
		for _, line := range capture[max(0, len(capture)-h+len(lines)):] {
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
			line := "  " + p.id + "  " + p.command
			if p.claimed || p.running || p.state != "" {
				line += "  ·  " + p.status()
			}
			add(line, muted, false)
		}
	} else {
		add("", text, false)
		add(r.agent, blue, true)
		if r.claimed || r.running || r.state != "" {
			add("● "+r.status()+age(r.pane), hue(r.pane), false)
		}
		add(r.location(), muted, false)
		if m.tab == recent {
			heading("Cleared · " + elapsed(r.clear.at) + " ago")
			wrap(r.clear.state + "  " + readable(r.clear.reason))
		}
		if r.state != "" {
			heading("Current request")
			wrap(r.state + "  " + readable(r.mark.reason))
			if r.mark.until > 0 {
				add("Resumes at "+wakeTime(r.mark.until), mauve, false)
			}
		}
		if r.project+r.task+r.activity != "" {
			heading("Task")
			wrap(r.project)
			wrap(r.task)
			wrap(r.activity)
		}
		heading("Directory")
		wrap(r.path)
		if m.repo.root != "" {
			heading("Git")
			wrap("Worktree  " + m.repo.root)
			wrap("Branch    " + m.repo.branch)
		}
		if r.cachedPR != "" {
			wrap("PR / CI   " + r.cachedPR)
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
			add(fmt.Sprintf("%s %4s  %s", edge, elapsed(e.at), label), hue(pane{state: e.kind}), false)
		}
	}
	for len(lines) < h {
		add("", text, false)
	}
	return lines
}

func (m *model) panelWidth() int {
	if m.w < 100 {
		return m.w - 2
	}
	return m.w - m.w*56/100 - 2
}

func (m *model) View() string {
	if m.w < 32 || m.h < 8 {
		return ansi.Truncate("Orbit · enlarge terminal", m.w, "")
	}
	w, h := m.w, m.bodyHeight()
	a := agents(m.ps)
	working := 0
	for _, r := range a {
		if r.running {
			working++
		}
	}
	tab := func(i int, label string) string {
		if m.tab == i {
			return paint(" "+label+" ", crust, blue, true)
		}
		return paint(" "+label+" ", text, mantle, false)
	}
	header := paint(" ◉ ORBIT  ", mauve, mantle, true)
	counts := [tabCount]int{0, len(inboxRows(m.ps, pending)), len(a), len(inboxRows(m.ps, snoozed)), len(inboxRows(m.ps, recent))}
	for i, label := range tabs {
		if w < 80 && m.tab != i {
			continue
		}
		if i != workspace {
			label += fmt.Sprintf(" %d", counts[i])
		}
		header += tab(i, label)
	}
	summary := fmt.Sprintf("● %d working   ○ %d idle  ", working, len(a)-working)
	if w < 80 {
		summary = "Tab ›  "
	}
	if l.Width(header)+l.Width(summary) > w {
		summary = ""
	}
	top := pair(header, paint(summary, muted, mantle, false), w, mantle)
	q := m.cur().query
	fg := text
	if q == "" {
		q = "Search sessions, projects, tasks…"
		fg = muted
	}
	search := pair(paint("  › ", blue, surface, true)+paint(q, fg, surface, false), paint(fmt.Sprintf(" %d  ", len(m.list)), muted, surface, false), w, surface)
	lines := []string{top, search, paint(strings.Repeat("─", w), edge, mantle, false)}
	left := w
	if m.preview {
		left = w - m.panelWidth() - 2
	}
	var body []string
	if left > 0 {
		for i := m.cur().top; i < len(m.list) && len(body)+m.rowHeight() <= h; i++ {
			r := m.list[i]
			on := i == m.cur().index
			if m.tab == 0 {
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
			body = append(body, fill(paint("  "+msg, muted, base, false), left, base))
		}
	}
	for len(body) < h {
		body = append(body, fill("", left, base))
	}
	if m.preview {
		panelWidth := w - left - 2
		title := " Details "
		if m.terminal {
			title = " Terminal "
		}
		body[0] += paint("╭─"+title+strings.Repeat("─", panelWidth-1-l.Width(title))+"╮", mauve, crust, true)
		rail := paint("│", edge, crust, false)
		details := m.details(panelWidth, h-2)
		start := min(m.offset, len(details)-(h-2))
		for i, line := range details[start : start+h-2] {
			body[i+1] += rail + line + rail
		}
		body[h-1] += paint("╰"+strings.Repeat("─", panelWidth)+"╯", edge, crust, false)
	}
	if m.help {
		keys := []string{"Orbit  /  Keys", "↑ ↓  Select    Enter  Jump", "← →  Collapse / expand", "Tab or Ctrl-A  Switch view", "Ctrl-K  Action palette", "Ctrl-N  New / split", "Ctrl-R  Rename", "Ctrl-D  Detach all clients", "Ctrl-X  Kill selected target", "Ctrl-T  Active", "Ctrl-G  Acknowledge", "Ctrl-S  Snooze", "Ctrl-O  Resume", "Ctrl-U  Clear query", "Ctrl-P or F2  Preview", "Ctrl-Y  Terminal / details", "PgUp / PgDn  Scroll details", "Esc  Close   ·   Ctrl-C  Quit"}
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
		hints = " ^G Ack   ^S Snooze   Enter Jump   ^P Panel   ? Help"
	case snoozed:
		hints = " ^O Resume   ^G Ack   Enter Jump   ^P Panel   ? Help"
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
	lines = append(lines, paint(strings.Repeat("─", w), edge, mantle, false), fill(paint(hints, green, mantle, false), w, mantle))
	return strings.Join(lines, "\n")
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
