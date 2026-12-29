package main

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Only the event loop applies scan progress, review measurements and results.
func (m *model) applyOverviewSize(v overviewSize) tea.Cmd {
	m.trees.overviewSizePending = ""
	if !m.trees.loading {
		m.trees.overviewSize = v
		if m.trees.sizes == nil {
			m.trees.sizes = map[string]string{}
		}
		for path, size := range v.sizes {
			m.trees.sizes[path] = size
		}
	}
	return m.measureOverview()
}

func (m *model) applyTreeSize(v treeSize) tea.Cmd {
	m.trees.sizes[v.path] = v.size
	if m.trees.ignoredSizes == nil {
		m.trees.ignoredSizes = map[string]map[string]string{}
	}
	m.trees.ignoredSizes[v.path] = v.ignored
	if m.trees.measuring == v.path {
		m.trees.measuring = ""
	}
	if m.treeView() {
		return m.treeSizeCmd()
	}
	return nil
}

func (m *model) applyBulkPrepared(v bulkPrepared) tea.Cmd {
	if m.overlay == v.d {
		v.d.size = v.size
		v.d.estimates = v.estimates
	}
	return nil
}

func (m *model) applyTreeUpdate(v treeUpdate) tea.Cmd {
	if m.treeView() && m.trees.loading && m.cur().index == 0 && m.trees.reveal == "" && m.overlay == nil && m.selected().section == checkingGroup && !m.selected().folded && m.cur().input.Value() == "" {
		m.cur().key = ""
	}
	m.trees.hints = v.hints
	m.trees.branches = v.branches
	m.trees.loading = v.next != nil
	m.trees.items = v.items
	m.trees.warning = v.warning
	m.trees.scanStatus = v.scanStatus
	if v.next != nil && !m.treeView() {
		return v.next
	}
	m.trees.next = time.Now().Add(m.pr.interval)
	if m.treeView() {
		m.resolveReveal(v.next == nil)
	}
	if m.treeView() || m.tab == overview {
		old := m.selected().key
		m.rebuild()
		if old != m.selected().key {
			m.offset = 0
		}
		if m.overlay != nil && !m.overlay.current(m.selected(), m.ps) {
			m.overlay = nil
		}
	}
	if m.treeView() {
		return tea.Batch(v.next, m.treeSizeCmd(), m.measureOverview())
	}
	if m.tab == overview {
		return tea.Batch(v.next, m.previewCmd())
	}
	return v.next
}

func (m *model) applyRecoveryList(v recoveryList) tea.Cmd {
	if m.overlay == v.dialog {
		if len(v.rows) == 0 {
			if v.dialog.parent != nil {
				v.dialog.size = first(v.warning, "No matching recovery records")
				return nil
			}
			m.overlay = nil
			m.notice = first(v.warning, "No saved archives or files")
			return nil
		}
		v.dialog.allRecords = v.rows
		v.dialog.records = v.rows
		v.dialog.size = first(v.warning, "Recovery · type to search")
	}
	return nil
}

func (m *model) applyBulkRun(v bulkRun) tea.Cmd {
	if v.next < len(v.targets) && !m.trees.stopping {
		m.trees.run = &v
		return v.step()
	}
	m.trees.run = nil
	if v.historyFailed {
		m.trees.lastReceipt = v.lastReceipt
	}
	m.trees.stopping = false
	m.notice = v.receiptSummary() + " · " + v.counts()
	if len(v.targets) == 1 {
		m.notice = v.outcome.message
	}
	if v.extra == "" && m.trees.unified {
		m.notice += " · L History"
	}
	if v.next < len(v.targets) {
		m.notice += fmt.Sprintf(" · stopped with %d left", len(v.targets)-v.next)
	}
	if v.historyFailed {
		m.notice += " · Receipt only in memory"
	}
	m.expires = time.Now().Add(8 * time.Second)
	m.trees.marks = nil
	m.trees.sizes = map[string]string{}
	m.trees.next = time.Time{}
	m.pr.detail.cache = nil
	return m.requestTrees(true)
}
