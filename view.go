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
	return m.finish(lines, m.footerHints(w, left))
}
