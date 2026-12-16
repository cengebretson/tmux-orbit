package main

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Delay the guarded clear so undo never recreates a stale marker.
type queuedAck struct {
	action
	tab int
	due time.Time
}

func deadline(until int64) string {
	if until == 0 {
		return ""
	}
	return fmt.Sprint(until)
}

func (m *model) queuePanes(tab int) []pane {
	if len(m.queued) == 0 || (tab != pending && tab != snoozed) {
		return m.ps
	}
	var visible []pane
panes:
	for _, p := range m.ps {
		for _, a := range m.queued {
			if a.current(row{pane: p}) {
				continue panes
			}
		}
		visible = append(visible, p)
	}
	return visible
}

// Both the timer and exit flush must wait for a valid snapshot.
func (m *model) dispatchableAcks() []queuedAck {
	if m.err != nil {
		return nil
	}
	return m.queued
}

func (m *model) reconcileAcks() {
	keep := m.queued[:0]
	for _, a := range m.queued {
		for _, p := range m.ps {
			if a.current(row{pane: p}) {
				keep = append(keep, a)
				break
			}
		}
	}
	m.queued = keep
}

func (m *model) stageAck(a action) tea.Cmd {
	index := m.cur().index
	m.queued = append(m.queued, queuedAck{action: a, tab: m.tab, due: time.Now().Add(5 * time.Second)})
	m.rebuild()
	if n := m.cardCount(); n > 0 && index >= n {
		m.move(0)
	}
	return m.resetPreview()
}

func (m *model) undoAck() tea.Cmd {
	i := len(m.queued) - 1
	if i < 0 {
		return nil
	}
	a := m.queued[i]
	m.queued = m.queued[:i]
	tab := a.tab
	if tab == overview {
		for _, r := range overviewRows(m.ps, func(pane) bool { return true }, false) {
			if a.current(r) && r.kind == leaf {
				m.folded[r.section] = false
				break
			}
		}
	}
	m.views[tab].key = a.paneID
	m.changeView(tab)
	if !a.current(m.selected()) {
		m.cur().input.Reset()
		m.cur().key = a.paneID
		m.rebuild()
	}
	m.notice = "Acknowledgement cancelled"
	m.expires = time.Now().Add(2 * time.Second)
	return m.resetPreview()
}

func (m *model) resetPreview() tea.Cmd {
	m.offset = 0
	m.repo = repository{}
	m.capture = ""
	return m.previewCmd()
}
