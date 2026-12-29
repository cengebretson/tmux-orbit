package main

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

func (m *model) handleKey(v tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.widgets.hover = false
	m.hoverKey, m.hoverTab, m.hoverPane = "", 0, ""
	k := v.String()
	if k == "ctrl+c" && m.trees.run != nil {
		m.trees.stopping = true
		return m, nil
	}
	if k == "ctrl+c" {
		return m, m.quitWhenIdle()
	}
	m.notice = ""
	m.expires = time.Time{}
	if m.busy {
		return m, nil
	}
	if m.overlay != nil {
		return m.dialogKey(v)
	}
	if m.help {
		m.helpKey(k)
		return m, nil
	}
	c := m.cur()
	if k == "ctrl+u" {
		c.input.Reset()
		return m, m.filterSearch()
	}
	if k == "tab" {
		if options := m.filterSuggestions(); len(options) > 0 {
			suffix := m.suffix(options)
			return m, m.editSearch(tea.PasteMsg{Content: suffix})
		}
	}
	if k == "alt+7" && m.pr.provider != "" {
		m.changeView(pulls)
		return m, m.resetPreview()
	}
	// Consuming a shortcut may legitimately produce no command.
	switch m.tab {
	case overview:
		if handled, cmd := m.overviewKey(k); handled {
			return m, cmd
		}
	case pulls:
		if handled, cmd := m.pullKey(k); handled {
			return m, cmd
		}
	}
	standaloneNav := m.pr.provider != "" && (k == "tab" || k == "shift+tab" || k == "alt+1")
	if m.standalone && !standaloneNav && attentionShortcut(k) {
		return m, nil
	}
	if k == "ctrl+right" {
		if suffix := m.completion(); suffix != "" {
			return m, m.editSearch(tea.PasteMsg{Content: suffix})
		}
	}
	switch k {
	case "left", "right", " ", "space":
		if c.input.Value() != "" {
			if v.Code == tea.KeySpace {
				v.Text = " "
			}
			return m, m.editSearch(v)
		}
	case "home", "end", "delete", "backspace", "ctrl+h", "ctrl+w", "ctrl+backspace", "ctrl+delete", "alt+backspace", "alt+delete", "ctrl+left", "ctrl+right", "alt+left", "alt+right":
		return m, m.editSearch(v)
	}
	var motion tea.Cmd
	old := m.selected().key
	switch k {
	case "esc":
		if m.saved != nil {
			m.restorePanel()
			return m, m.previewCmd()
		}
		return m, m.quitWhenIdle()
	case "f5":
		if m.err == nil && backTarget(m.ps, m.previous) != "" {
			m.returning = true
			return m, m.quitWhenIdle()
		}
		m.notice = "No previous pane available"
		return m, nil
	case "f4":
		if m.tab == recent {
			m.historyRange = (m.historyRange + 1) % len(historyHours)
			return m, m.filterSearch()
		}
	case "f3":
		return m, m.cycleActivity()
	case "f6":
		m.switchWidget(1)
		return m, nil
	case "f7":
		if m.widgets.enabled {
			m.widgets.paused = !m.widgets.paused
			m.widgets.ticks = 0
		}
		return m, nil
	case "ctrl+l":
		m.compact = !m.compact
		m.move(c.index)
	case "ctrl+z":
		return m, m.undoAck()
	case "ctrl+e":
		m.expandedHistory = !m.expandedHistory
		m.manual, m.preview, m.terminal = true, true, false
		m.offset = 0
	case "ctrl+f":
		m.expand(true)
	case "alt+1", "alt+2", "alt+3", "alt+5", "alt+6":
		switch k {
		case "alt+2":
			m.jumpSection(attention)
		case "alt+1":
			m.changeView(workspace)
		case "alt+3":
			m.changeView(active)
		case "alt+5":
			m.changeView(recent)
		case "alt+6":
			m.changeView(overview)
		}
	case "?":
		m.helpOffset = 0
		m.help = true
	case "tab", "shift+tab", "ctrl+a", "ctrl+t":
		m.switchView(k)
	case "ctrl+k", "ctrl+n", "ctrl+r", "ctrl+x", "ctrl+d":
		m.openAction(k)
		return m, nil
	case "ctrl+g":
		return m, m.acknowledge()
	case "pgdown", "pgup":
		step := max(1, m.panelHeight()-3)
		if k == "pgup" {
			step = -step
		}
		m.scroll(step)
	case "up":
		motion = m.navigate(c.index - 1)
	case "down":
		motion = m.navigate(c.index + 1)
	case "left", "right":
		if m.tab == overview && len(m.list) > 0 && (k == "left" || m.list[c.index].folded) {
			m.toggleSection(c.index, k == "left")
		} else if m.tab == overview && m.selected().kind == session && k == "right" {
			m.views[workspace].key = m.selected().key
			m.views[workspace].input.Reset()
			delete(m.closed, m.selected().key)
			m.changeView(workspace)
		} else if m.tab == workspace {
			m.fold(k == "right")
		}
	case "ctrl+p", "f2":
		if m.saved != nil {
			m.restorePanel()
			return m, m.previewCmd()
		}
		m.manual = true
		m.preview = !m.preview
	case "ctrl+y":
		m.offset = 0
		m.manual = true
		m.preview = true
		m.terminal = !m.terminal
	case "enter":
		if m.tab == overview && len(m.list) > 0 && m.list[c.index].folded {
			m.toggleSection(c.index, false)
		} else if m.err == nil && old != "" {
			m.jump = m.selected().destination()
			return m, m.quitWhenIdle()
		}
	case "space", " ":
		m.expand(false)
	default:
		if v.Text != "" && v.Mod&tea.ModAlt == 0 {
			v.Text = safe(v.Text)
			return m, m.editSearch(v)
		}
		return m, nil
	}
	if old != m.selected().key {
		m.offset = 0
		m.repo = repository{}
		m.capture = ""
	}
	return m, tea.Batch(motion, m.previewCmd())
}

func (m *model) overviewKey(k string) (bool, tea.Cmd) {
	if k == "f8" && m.pr.provider == "github" {
		return true, tea.Batch(m.pullAction("pr-refresh"), m.requestTrees(true))
	}
	if r := m.selected(); r.overviewItem() {
		switch k {
		case "ctrl+g":
			if r.pr != nil {
				return true, m.nextPullAction()
			}
			return true, nil
		case "ctrl+f":
			m.expand(false)
			return true, m.previewCmd()
		case "enter":
			if r.pr != nil {
				return true, m.pullAction("pr-open")
			}
			return true, m.openCandidates(r.cleanup.trees == 0)
		case "f9":
			if r.pr != nil {
				return true, m.pullAction("pr-issue")
			}
		case "ctrl+o":
			if r.pr != nil {
				return true, m.pullAction("pr-open")
			}
			return true, nil
		case "ctrl+y", "ctrl+e", "ctrl+r", "ctrl+x", "ctrl+n", "ctrl+d":
			return true, nil
		}
	}
	return false, nil
}

func (m *model) pullKey(k string) (bool, tea.Cmd) {
	c := m.cur()
	if k == "ctrl+g" && !m.treeView() {
		return true, m.nextPullAction()
	}
	if k == "f10" {
		return true, m.toggleCleanup()
	}
	if m.treeView() && m.trees.unified && m.trees.marks == nil && c.input.Value() == "" {
		if k == "R" {
			return true, m.recoveryBrowser()
		}
		if k == "L" {
			return true, m.treeAction("tree-receipt")
		}
	}
	if k == "A" && m.treeView() && m.trees.unified && (m.cur().input.Value() == "" || m.trees.marks != nil) {
		return true, m.auditPreview()
	}
	if k == "f4" {
		return true, m.cyclePullView(1)
	}
	if m.treeView() {
		if m.trees.marks == nil && (k == "ctrl+a" || (k == "space" || k == " ") && m.cleanupSpace() && m.markable(m.selected())) {
			m.selectReady(k == "ctrl+a")
			return true, nil
		}
		if m.trees.marks != nil {
			switch k {
			case "ctrl+a":
				m.markTrees(true)
				return true, nil
			case "space", " ":
				m.markTrees(false)
				return true, nil
			case "esc":
				m.trees.marks = nil
				return true, nil
			case "enter":
				if m.trees.audit && len(m.trees.marks) > 0 {
					return true, m.auditPreview()
				}
				return true, m.previewBulk()
			}
		}
	}
	if len(m.list) > 0 && c.input.Value() == "" && (k == "left" || k == "right" || k == "enter" && m.list[c.index].folded) {
		m.foldPullGroup(c.index, k == "left")
		return true, m.previewCmd()
	}
	if m.treeView() {
		switch k {
		case "f8":
			return true, m.treeAction("tree-refresh")
		case "enter":
			return true, m.treeAction("enter")
		}
	}
	switch k {
	case "f9":
		return true, m.pullAction("pr-issue")
	case "f8":
		return true, m.pullAction("pr-refresh")
	case "enter":
		return true, m.pullAction("enter")
	case "ctrl+o":
		return true, m.pullAction("pr-open")
	case "ctrl+f":
		if m.selected().key != "" || m.saved != nil {
			m.expand(false)
			return true, m.previewCmd()
		}
		return true, nil
	case "ctrl+y", "ctrl+g", "ctrl+e", "ctrl+r", "ctrl+x", "ctrl+n", "ctrl+d":
		return true, nil
	}
	return false, nil
}
