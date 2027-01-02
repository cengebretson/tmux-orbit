package main

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
)

type panelState struct{ visible, terminal, manual bool }

func (m *model) restorePanel() {
	if m.saved == nil {
		return
	}
	m.preview, m.terminal, m.manual = m.saved.visible, m.saved.terminal, m.saved.manual
	if !m.manual {
		m.preview = m.w >= 120
	}
	m.saved = nil
	m.offset = 0
}
func (m *model) expand(terminal bool) {
	if m.saved != nil && terminal == m.terminal {
		m.restorePanel()
		return
	}
	if m.saved == nil {
		m.saved = &panelState{m.preview, m.terminal, m.manual}
	}
	m.preview, m.manual, m.terminal = true, true, terminal
	m.offset = 0
}

// Tab still accepts search completions before this guard.
func attentionShortcut(key string) bool {
	switch key {
	case "tab", "shift+tab", "ctrl+a", "ctrl+t", "ctrl+e", "ctrl+z", "ctrl+g",
		"alt+1", "alt+2", "alt+3", "alt+5", "alt+6", "f3", "f4", "f6", "f7":
		return true
	}
	return false
}

func (m *model) changeView(tab int) {
	if tab != pulls {
		m.trees.marks = nil
		m.trees.reveal = ""
	}
	m.restorePanel()
	if tab == pulls {
		m.terminal = false
	}
	m.tab = tab
	if tab != workspace {
		m.lastInbox = tab
	}
	m.auto = false
	m.rebuild()
}
func (m *model) scroll(delta int) {
	if !m.preview || m.w < 32 || m.h < 8 {
		return
	}
	h := m.panelHeight() - 2
	limit := len(m.details(m.panelWidth(), h)) - h
	if m.terminal && !m.selected().overviewItem() {
		delta = -delta
	}
	m.offset = max(0, min(limit, min(m.offset, limit)+delta))
}
func (m *model) leftWidth() int {
	if !m.preview {
		return m.innerWidth()
	}
	return m.innerWidth() - m.panelWidth() - 2 - m.gap()
}
func (m *model) counts() [tabCount]int {
	var c [tabCount]int
	c[pulls] = len(m.pr.items)
	if m.standalone {
		return c
	}
	for i := pending; i < overview; i++ {
		if i == recent {
			seen := map[string]bool{}
			for _, p := range m.ps {
				if !seen[p.id] {
					seen[p.id] = true
					for _, e := range p.retainedEvents() {
						if e.at >= m.now.Unix()-historyDay {
							c[i]++
						}
					}
				}
			}
			continue
		}
		for _, r := range inboxRows(m.queuePanes(i), i) {
			if i != pending || r.waiting() {
				c[i]++
			}
		}
	}
	return c
}

// Hit testing uses the same cell widths and collapse rules as the renderer.
func (m *model) mouse(msg tea.MouseMsg) tea.Cmd {
	v := msg.Mouse()
	if m.busy || m.w < 32 || m.h < 8 {
		return nil
	}
	_, pressed := msg.(tea.MouseClickMsg)
	click := pressed && v.Button == tea.MouseLeft
	delta := 0
	switch v.Button {
	case tea.MouseWheelUp:
		delta = -1
	case tea.MouseWheelDown:
		delta = 1
	}
	if m.help {
		if delta != 0 {
			m.scrollHelp(delta * 3)
		}
		return nil
	}
	x, y := v.X, v.Y
	tabsY, bodyY := m.tabsY(), m.bodyY()
	if m.framed() {
		x -= 3
	}
	if d := m.overlay; d != nil {
		if d.key == "doctor" {
			if delta != 0 {
				return m.doctorKey(d, map[int]string{-1: "up", 1: "down"}[delta])
			}
			return nil
		}
		if d.reportPanel() {
			box := d.bounds(m.innerWidth(), m.bodyHeight())
			if delta != 0 {
				return m.recoveryKey(d, map[int]string{-1: "up", 1: "down"}[delta])
			}
			if click && x > box.x && x < box.x+box.width-1 && y == bodyY+box.y+box.height-2 {
				return m.recoveryKey(d, "enter")
			}
			return nil
		}
		if d.key == "tree-audit" {
			box := d.bounds(m.innerWidth(), m.bodyHeight())
			if delta != 0 {
				return m.auditKey(d, map[int]string{-1: "up", 1: "down"}[delta])
			}
			if click && box.height >= 5 && y == bodyY+box.y+box.height-2 && x >= box.x+1 && x < box.x+box.width-1 {
				return m.auditKey(d, "enter")
			}
			return nil
		}
		if d.key == "tree-bulk" && delta != 0 {
			return m.bulkKey(d, map[int]string{-1: "up", 1: "down"}[delta])
		}
		if len(d.options) > 0 {
			box := d.bounds(m.innerWidth(), m.bodyHeight())
			d.hover = 0
			if x > box.x && x < box.x+box.width-1 && y >= bodyY+box.y+box.start && y < bodyY+box.y+box.height-1 {
				j, heading := d.paletteIndex(y-bodyY-box.y, box)
				if !heading && j >= 0 && j < len(d.options) {
					d.hover = j + 1
					if click {
						d.index = j
					}
				}
			}
		}
		return nil
	}
	_, motion := msg.(tea.MouseMotionMsg)
	if motion {
		m.widgets.hover = false
	}
	if y == tabsY && m.framed() && !m.standalone && (click || m.widgets.enabled && (motion || delta != 0)) {
		counts := m.counts()
		nav, _ := m.navigation(m.innerWidth(), counts)
		working, idle := m.stats()
		stats, _ := m.counters(m.innerWidth(), working, counts[pending], idle)
		chart, start := m.activityPosition(m.innerWidth(), l.Width(nav), l.Width(stats))
		end := start + l.Width(chart)
		if x >= start && x < end {
			m.widgets.hover = true
			if delta != 0 {
				m.switchWidget(delta)
				return nil
			}
			if click {
				if x >= end-l.Width(m.rangeLabel()) {
					return m.cycleActivity()
				}
				m.changeView(recent)
				return m.resetPreview()
			}
		}
	}
	if motion {
		m.hoverKey, m.hoverTab = "", 0
		m.hoverPane = m.mapTarget(x, y-bodyY)
		if x >= 0 && x < m.innerWidth() && y == tabsY {
			_, tabs := m.navigation(m.innerWidth(), m.counts())
			for _, t := range tabs {
				if x >= t.start && x < t.end {
					m.hoverTab = t.tab + 1
				}
			}
		} else if x >= 0 && x < m.leftWidth() && y >= bodyY {
			if i := m.hitRow(y - bodyY); i >= 0 {
				m.hoverKey = m.list[i].key
			}
		}
		return nil
	}
	if x < 0 || x >= m.innerWidth() || (!click && delta == 0) {
		return nil
	}
	if click && y == 1 && m.framed() {
		working, idle := m.stats()
		_, hits := m.counters(m.innerWidth(), working, m.counts()[pending], idle)
		for _, hit := range hits {
			if x < hit.start || x >= hit.end {
				continue
			}
			switch hit.tab {
			case workingHit:
				m.jumpSection(inProgress)
			case doneHit:
				m.jumpSection(completed)
			case waitingHit:
				m.jumpSection(attention)
			case idleHit:
				m.views[active].input.Reset()
				m.changeView(active)
				for i, r := range m.list {
					if r.status() == "Idle" {
						m.move(i)
						break
					}
				}
			}
			return m.resetPreview()
		}
	}
	if m.tab == pulls && y >= bodyY-m.panelLift() && y < bodyY && x >= m.pullNavWidth() {
		if delta != 0 && x >= m.leftWidth()+m.gap() {
			m.scroll(delta * 2)
		}
		return nil
	}
	if click && m.showCleanupSummary() && y == m.bodyY()-1 {
		return m.cleanupClick(x)
	}
	if m.tab == pulls && y == m.pullNavY() {
		if delta != 0 {
			return m.cyclePullView(delta)
		}
		_, hits := m.pullNavigation(m.pullNavWidth())
		for _, hit := range hits {
			if x >= hit.start && x < hit.end {
				if hit.tab == workerHit {
					return m.openDoctor()
				}
				if hit.tab == cleanupList {
					return m.toggleCleanup()
				}
				return m.selectPullView(hit.tab)
			}
		}
		return nil
	}
	if click && y == m.searchY() {
		m.placeCaret(x)
		return nil
	}
	var glideCmd tea.Cmd
	old := m.selected().key
	if click && y == tabsY {
		counts := m.counts()
		_, hits := m.navigation(m.innerWidth(), counts)
		for _, b := range hits {
			if x >= b.start && x < b.end {
				m.changeView(b.tab)
				break
			}
		}
	} else {
		y -= bodyY
		if y < 0 || y >= m.bodyHeight() {
			return nil
		}
		if x >= m.leftWidth() {
			if click {
				if target := m.mapTarget(x, y); target != "" {
					m.jump = target
					return m.quitWhenIdle()
				}
			}
			if delta != 0 && x >= m.leftWidth()+m.gap() {
				m.scroll(delta * 2)
			}
			return nil
		}
		if delta != 0 {
			glideCmd = m.navigate(m.cur().index + delta)
		} else if click {
			if m.tab == overview || m.tab == pulls {
				for _, slot := range m.slots() {
					if (slot.heading && y == slot.y-1) || (m.list[slot.index].folded && y == slot.y) {
						if m.tab == pulls {
							m.foldPullGroup(slot.index, !m.list[slot.index].folded)
						} else {
							m.toggleSection(slot.index, !m.list[slot.index].folded)
						}
						return m.resetPreview()
					}
				}
			}
			if m.tab == active {
				for _, hint := range m.agentHints(m.slots(), m.leftWidth()) {
					if y == hint.y && x >= hint.x && x < hint.x+l.Width(hint.text)+2 {
						m.navigate(hint.target)
						return m.resetPreview()
					}
				}
			}
			if i := m.hitRow(y); i >= 0 {
				glideCmd = m.navigate(i)
				if m.treeView() && m.showTreeMark(m.list[i]) {
					for _, s := range m.slots() {
						if s.index == i && y == s.y {
							start := 1
							if s.height == 2 {
								start = 2
							}
							if x >= start && x < start+3 {
								m.selectReady(false)
								return m.resetPreview()
							}
						}
					}
				}
			}
		}
	}
	if old == m.selected().key && m.tab != pulls {
		return nil
	}
	m.offset = 0
	m.repo = repository{}
	m.capture = ""
	return tea.Batch(glideCmd, m.previewCmd())
}

type tabHit struct{ tab, start, end int }

var ticketKey = regexp.MustCompile("^[A-Z][A-Z0-9]+-[0-9]+\\b")

func (m *model) extraAction(key string) tea.Cmd {
	r := m.selected()
	if r.key == "" || m.err != nil {
		return nil
	}
	if key == "favorite" {
		value := "1"
		if r.favorite {
			value = "0"
		}
		m.busy = true
		m.epoch++
		return func() tea.Msg {
			if _, err := tm("set-option", "-p", "-t", r.id, "@orbit_favorite", value); err != nil {
				return result("Pin update failed")
			}
			if value == "1" {
				return result("Pinned in Agents")
			}
			return result("Unpinned")
		}
	}
	value := map[string]string{"copy-path": r.directory(), "copy-branch": m.repo.branch, "copy-ticket": ticketKey.FindString(r.project)}[key]
	if value == "" {
		return nil
	}
	return func() tea.Msg {
		// Use stdin so even strings ending in a semicolon remain literal data.
		if err := copyBuffer(value); err != nil {
			return copyResult("Copy failed")
		}
		return copyResult("Copied to tmux buffer")
	}
}

type copyResult string

func copyBuffer(value string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "tmux", "load-buffer", "-w", "-")
	cmd.Stdin = strings.NewReader(value)
	return cmd.Run()
}

func (m *model) workingRow(r row, w int, on bool, cols listColumns) string {
	bg, prefix := m.rowBackground(r), " "
	if r.key == m.hoverKey {
		bg = tint(blue)
	}
	if on {
		bg, prefix = surface, "›"
	}
	status, t, _ := m.badge(r.pane)
	left := paint(prefix+padded(m.identity(r.pane), cols.agent+3)+"  "+first(projectName(r.project), r.task, r.wname), text, bg, on)
	right := m.timing(r.pane, cols.timing(status, t, w), t, blue, bg, on)
	return m.roundedRow(pair(left, right, w-2, bg), bg, mantle)
}

func (m *model) panelBorder(w, h, start, total int, tone string) string {
	note := ""
	if total > h {
		note = fmt.Sprintf(" %d–%d / %d  PgUp PgDn ", start+1, start+h, total)
		if l.Width(note) > w-2 {
			note = fmt.Sprintf(" %d/%d ", start+h, total)
		}
	}
	hint := ""
	if !m.terminal || m.selected().overviewItem() {
		label := " Ctrl-Y View terminal "
		if m.tab == pulls || m.selected().overviewItem() {
			label = " Ctrl-F Expand "
			if m.saved != nil {
				label = " Esc Back "
			}
		}
		if w-l.Width(note) >= l.Width(label)+4 {
			hint = paint("╰─", tone, mantle, false) + paint(label, muted, mantle, false)
		}
	}
	if hint == "" {
		hint = paint("╰", tone, mantle, false)
	}
	return hint + paint(strings.Repeat("─", w+1-l.Width(hint)-l.Width(note))+note+"╯", tone, mantle, false)
}

func (m *model) hitRow(y int) int {
	for _, slot := range m.slots() {
		line := y - slot.y
		if line < 0 || line >= slot.height {
			continue
		}
		if slot.height > 4 && line == slot.height-1 {
			return -1
		}
		if line == 3 && slot.height == 4 {
			if _, note := m.cardText(m.list[slot.index].pane, m.leftWidth()-7); note == "" {
				return -1
			}
		}
		return slot.index
	}
	return -1
}
