package main

import (
	"fmt"
	"strings"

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
	case "Input":
		return peach
	case "Blocked":
		return red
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
	if p.status() == "Working" && p.started > 0 {
		minutes := (m.now.Unix() - p.started) / 60
		switch {
		case minutes >= 60:
			return mauve
		case minutes >= 30:
			return lavender
		case minutes >= 10:
			return sapphire
		}
	}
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

func (m *model) details(w, h int) []string {
	r := m.selected()
	if r.cleanup != nil {
		return r.cleanup.details(w, h)
	}
	if r.tree != nil {
		return m.treeDetails(r, w, h)
	}
	if r.pr != nil {
		return m.pullDetails(r, w, h)
	}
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
		case "Project":
			color, icon = accents[pulls], ""
		case "Git":
			color, icon = green, "󰊢"
		}
		if h >= 19 {
			add("", text, false)
		}
		if s == "Project" && m.saved == nil {
			if p := m.panePull(r); p != nil && p.Jira.Key != "" {
				s += "  ·  " + safe(strings.TrimSpace(p.Jira.Key+"  "+p.Jira.Status))
			}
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
		if m.tab == pulls && len(m.list) > 0 && m.list[m.cur().index].folded {
			add("Group collapsed", muted, true)
			add("Enter to expand", sapphire, false)
		} else {
			add("No selection", muted, false)
		}
	} else if m.terminal {
		for _, line := range strings.Split(first(m.capture, "Reading pane…"), "\n") {
			terminalLine(line, text)
		}
	} else if r.hasChildren() {
		lines = append(lines, m.workspaceDetails(r, w, h)...)
		if p := m.panePull(r); p != nil {
			heading("Project")
			lines = append(lines, m.projectLines(r, p, w)...)
		}
	} else {
		add(m.previewLocation(r.pane, w-4), muted, false)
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
		linked := m.panePull(r)
		if linked != nil {
			heading("Project")
			lines = append(lines, m.projectLines(r, linked, w)...)
		}
		if r.path != "" && (linked == nil || m.saved != nil) {
			heading("Directory")
			wrap(shortPath(r.path), false)
		}
		if linked == nil && m.repo.root != "" {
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
	foreground := m
	if m.overlay != nil {
		backdrop := *m
		backdrop.dimBackdrop = true
		m = &backdrop
	}
	left := m.leftWidth()
	showPanel := m.preview && len(m.list) > 0
	if !showPanel {
		left = w
	}
	var body []string
	if left > 0 {
		cards := m.cardCount()
		var cols listColumns
		var prCols pullColumns
		if m.treeView() {
			for i, r := range m.list {
				prCols.counts[r.section] += max(1, r.count)
				if r.tree != nil {
					repo := first(r.tree.repo, r.tree.root)
					if i == 0 {
						prCols.shared = repo
					} else if prCols.shared != repo {
						prCols.shared = ""
					}
				}
			}
		} else if m.tab == pulls {
			prCols = m.pullColumns(left)
		} else {
			cols = m.columns(left)
		}
		slots := m.slots()
		for _, slot := range slots {
			i := slot.index
			if m.tab == pulls {
				if slot.gap {
					body = append(body, fill("", left, mantle))
				}
				if slot.heading || m.list[i].folded {
					body = append(body, m.pullHeading(i, left, prCols))
					if m.list[i].folded {
						continue
					}
				}
				if slot.height == 2 {
					body = append(body, m.pullListEntry(m.list[i], left, i == m.cur().index, prCols)...)
				} else if m.treeView() {
					body = append(body, m.treeLine(m.list[i], left, i == m.cur().index, prCols.shared))
				} else {
					body = append(body, m.pullLine(m.list[i], left, i == m.cur().index, prCols))
				}
				continue
			}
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
		if hints := m.agentHints(slots, left); len(hints) > 0 {
			y := hints[0].y
			for len(body) <= y {
				body = append(body, "")
			}
			line := ""
			for _, hint := range hints {
				line = fill(line, hint.x, mantle) + m.pill(hint.text, sapphire, tint(sapphire), mantle)
			}
			body[y] = fill(line, left, mantle)
		}
		if len(body) == 0 {
			msg := "No matching items · Ctrl-U clears search"
			if m.treeView() && m.trees.loading {
				msg = "Checking for matches…"
			}
			if !m.ready {
				msg = "Loading workspace…"
			} else if m.cur().input.Value() == "" {
				msg = "No visible sessions"
				switch m.tab {
				case pulls:
					if m.treeView() {
						msg = first(m.trees.warning, "No linked worktrees")
						if m.trees.branchMode {
							msg = first(m.trees.warning, "No local branches")
						}
						if m.trees.loading {
							msg = "Scanning worktrees…"
						}
						break
					}
					msg = "No open pull requests"
					if m.pr.loading {
						msg = "Loading pull requests…"
					} else if m.pr.warning != "" {
						msg = m.pr.warning
					}
				case pending:
					msg = fmt.Sprintf("All caught up · %d working", working)
					if left >= 61 {
						msg += " · Ctrl-T Agents"
					}
				case recent:
					msg = "No events in this range · F4 changes range"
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
	lift := m.panelLift()
	if lift > 0 {
		start := len(lines) - lift
		prefix := make([]string, lift)
		for i, line := range lines[start:] {
			prefix[i] = fill(line, left, mantle)
		}
		lines = lines[:start]
		body = append(prefix, body...)
		h += lift
	}
	if showPanel {
		panelWidth := m.panelWidth()
		for i := range body {
			body[i] += fill("", m.gap(), mantle)
		}
		title := "Details"
		var runtimeStamp string
		color := mauve
		r := m.selected()
		if r.cleanup != nil {
			title, color = "Housekeeping", accents[pulls]
		} else if r.tree != nil {
			title = safe(first(r.tree.repo, "Worktree"))
			color = accents[pulls]
		} else if r.pr != nil {
			title = safe(r.key)
			color = accents[pulls]
		} else if r.hasChildren() && !m.terminal {
			if r.kind == window {
				title = m.previewLocation(r.pane, panelWidth-6)
			} else {
				title = m.identityTitle(r)
			}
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
				if r.status() == "Working" {
					runtimeStamp = stamp
				}
				color = c
			}
		}
		title = " " + ansi.Truncate(title, panelWidth-6, "…") + " "
		tone := panelTone(color)
		bg := tint(color)
		var caption string
		if prefix, ok := strings.CutSuffix(title, runtimeStamp+" "); runtimeStamp != "" && ok {
			caption = paint(prefix, color, bg, true) + paint(runtimeStamp+" ", m.ageTone(r.pane, color), bg, true)
		} else {
			caption = paint(title, color, bg, true)
		}
		body[0] += paint("╭─", tone, mantle, false) + m.roundedRow(caption, bg, mantle) + paint(strings.Repeat("─", panelWidth-3-l.Width(title))+"╮", tone, mantle, false)
		rail := paint("│", tone, mantle, false)
		details := m.details(panelWidth, h-2)
		limit := len(details) - (h - 2)
		start := min(m.offset, limit)
		if m.terminal && !r.overviewItem() {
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
		m = foreground
		m.overlay.render(body[lift:], w, m)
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
	}
	if m.tab == pulls {
		hints = " Enter Open   F8 Refresh   ^P Details   ^K Actions   Tab View   ? Help"
		if m.selected().id != "" {
			hints = " Enter Jump   ^O Open   F8 Refresh   ^P Details   ^K Actions   Tab View   ? Help"
		}
	}
	if m.treeView() {
		action := "Expand"
		if m.selected().id != "" {
			action = "Jump"
		} else if m.selected().pr != nil {
			action = "Open"
		}
		next := "Branches"
		if m.trees.branchMode {
			next = "PRs"
		}
		hints = " F4 " + next + "   Enter " + action + "   ^K Actions   F8 Refresh   ^P Details   ? Help"
		if m.trees.run == nil && !m.trees.loading && m.selected().tree != nil && m.selected().section == readyGroup && m.cleanupSpace() {
			hints = " Space Select   ^A All safe   ^K Actions   " + hints
		}
	} else if m.tab == pulls {
		hints = " F4 Worktrees  " + hints
	}
	if m.tab == pulls && m.selected().pr != nil && m.selected().pr.Jira.URL != "" {
		hints = strings.Replace(hints, "F8 Refresh", "F9 Jira   F8 Refresh", 1)
	}
	if m.compact {
		hints = strings.Replace(hints, "^L Compact", "^L Spacious", 1)
	}
	if m.tab == pulls {
		if m.saved != nil {
			hints = " Esc Back   PgUp PgDn Scroll   ↑↓ Select   " + strings.TrimSpace(strings.Replace(hints, "^P Details   ", "", 1))
		} else {
			hints = strings.Replace(hints, "F8 Refresh", "^F Expand   F8 Refresh", 1)
		}
	} else if m.saved != nil {
		hints = " Esc Back   ^Y Mode   PgUp Scroll   Enter Jump"
	}
	if m.tab == overview && m.selected().overviewItem() {
		hints = " Enter Open   ^K Actions   ^F Expand   Tab View   ? Help"
		if m.saved != nil {
			hints = " Esc Back   PgUp PgDn Scroll   Enter Open   ^K Actions"
		}
	}
	if m.tab == pulls && len(m.list) > 0 && m.list[m.cur().index].folded {
		hints = " Enter Expand   F4 Cycle   F8 Refresh   ? Help"
	}
	if m.treeView() && m.trees.marks != nil {
		hints = fmt.Sprintf(" %d selected   Space Toggle   ^A All safe   Enter Review   Esc Cancel", len(m.trees.marks))
	}
	if m.tab == pulls && !m.trees.unified && m.trees.marks == nil && m.saved == nil {
		hints = " F10 Cleanup  " + hints
	}
	if m.treeView() && m.trees.unified {
		hints = " Space Select   ^A Safe   F10 Back   ^K Actions   R Recovery   L Receipt   A Audit prompt"
		if len(m.trees.marks) > 0 {
			hints = fmt.Sprintf(" %d selected   Enter Review   A Audit prompt   Esc Clear", len(m.trees.marks))
		}
	}
	if m.overlay != nil {
		hints = " y Confirm   n / Esc Cancel"
		if m.overlay.reportPanel() {
			hints = " ↑↓ Browse   PgUp PgDn Page   Esc Back"
		}
		if m.overlay.key == "tree-audit" {
			hints = " Enter Copy to clipboard   PgUp PgDn Scroll   Esc Back"
		}
		if m.overlay.key == "tree-bulk" {
			hints = " D Details   PgUp PgDn Review   Esc Cancel"
		}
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
	if m.err != nil {
		hints = " Refresh failed · jump disabled · retrying"
		if len(m.queued) > 0 {
			hints = " Refresh failed · acks paused · exit cancels queued acks"
		}
	}
	return m.finish(lines, hints)
}

type dialogBounds struct{ x, y, width, height, first, start int }

func (d *dialog) treeLines(w int) []string {
	t := d.target.tree
	lines := []string{d.title()}
	fields := []string{t.branch, first(t.path, t.root), fmt.Sprintf("%s  ·  %.12s", t.evidence(), t.head)}
	if d.key == "tree-local-archive" {
		fields = append(fields, "Unpublished commits · remove local branch name only", "Keep history under "+t.archiveRef())
	}
	if d.key == "tree-backup" {
		fields = append(fields, "Private ZIP in Git directory · includes ignored files and secrets · excludes .git and staged-only versions")
	}
	if d.key == "tree-stop" {
		fields = append(fields, t.activity, "May affect other users of these containers", first(t.hook, t.names))
	}
	if t.archiveOnly() {
		fields = append(fields, "Recover from "+t.archiveRef())
	}
	if notice := t.copyNotice(); notice != "" {
		fields = append(fields, notice)
	}
	for _, s := range append(fields, "Local only  ·  y Confirm  /  Esc Cancel") {
		lines = append(lines, strings.Split(ansi.Hardwrap(safe(s), max(1, w-4), true), "\n")...)
	}
	return lines
}
func (d *dialog) treeFits(w, h int) bool {
	return w >= 42 && h >= len(d.treeLines(min(96, w-2)))+2
}

func (d *dialog) bounds(w, h int) dialogBounds {
	width := min(68, w-2)
	n, start := min(h, 6), 3
	if d.key == "tree-bulk" || d.key == "tree-audit" || d.reportPanel() {
		width = min(96, w-2)
		n = h
		if d.key == "tree-bulk" {
			lines, _ := d.bulkLines(width, h)
			n = min(h, len(lines)+2)
		}
	} else if treeRemoval(d.key) {
		width = min(96, w-2)
		n = min(h, len(d.treeLines(width))+2)
	}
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
	var cleanup []string
	if d.key == "tree-bulk" {
		cleanup, _ = d.bulkLines(width, n)
		if width < 44 || n < 6 || (d.bundle && width < 54) || (m.trees.unified && len(d.targets) > 1 && width < 54) {
			cleanup = []string{"Enlarge to confirm · Esc back"}
		}
	} else if treeRemoval(d.key) {
		cleanup = d.treeLines(width)
		if !d.treeFits(w, len(body)) {
			cleanup = []string{"Enlarge to confirm · Esc back"}
		}
	}
	if treeRemoval(d.key) || d.key == "ctrl+x" || d.key == "ctrl+d" {
		color = red
	}
	var audit []string
	var reportHint string
	if d.reportPanel() {
		audit, reportHint = d.recoveryLines(width, n)
		color = sapphire
	}
	if d.key == "tree-audit" {
		audit, _ = d.auditLines(width, n)
		color = sapphire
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
		if d.reportPanel() {
			s, fg := d.size, sapphire
			if i == n-2 {
				s, fg = reportHint, peach
			} else if i > 1 {
				s, fg = "", text
				if i-2 < len(audit) {
					s = audit[i-2]
				}
				if strings.HasPrefix(s, "› ") {
					fg = green
				}
			}
			line(i, rail+fill(paint(" "+s, fg, crust, i == 1 || fg == green), width-2, crust)+rail)
			continue
		}
		if d.key == "tree-audit" {
			s, fg := d.size, sapphire
			if n < 5 {
				s = "Enlarge · Esc back"
			} else if i == n-2 {
				label := " Copy to clipboard "
				if width >= 44 {
					label += " [Enter] "
				}
				line(i, rail+m.roundedRow(fill(paint(label, crust, sapphire, true), width-4, sapphire), sapphire, crust)+rail)
				continue
			} else if i > 1 {
				s = ""
				fg = text
				if i-2 < len(audit) {
					s = audit[i-2]
				}
			}
			line(i, rail+fill(paint(" "+s, fg, crust, i == 1), width-2, crust)+rail)
			continue
		}
		if d.key == "ctrl+k" {
			line(i, rail+d.paletteLine(i, box, m)+rail)
			continue
		}
		fg, bg := text, crust
		s := ""
		switch {
		case cleanup != nil:
			if i <= len(cleanup) {
				s = cleanup[i-1]
			}
			if i == 1 {
				fg = red
			} else if d.key == "tree-bulk" {
				switch {
				case i == 2:
					fg = sapphire
				case i == len(cleanup):
					fg = peach
				case strings.HasPrefix(s, "    PR #"):
					fg = green
				case strings.HasPrefix(s, "    Remove duplicate"), strings.HasPrefix(s, "    Discard generated"):
					fg = peach
				case strings.HasPrefix(s, "    "):
					fg = muted
				default:
					fg = text
				}
			}
		case i == 1:
			s = d.title()
			fg = color
		case i == 2:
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
