package main

import "time"

type activityFeedback struct {
	changed                map[string]time.Time
	requestAt, completedAt time.Time
}

func (m *model) trackChanges(next []pane) {
	if m.static || !m.ready || m.err != nil {
		return
	}
	old := make(map[string]pane, len(m.ps))
	for _, p := range m.ps {
		old[p.id] = p
	}
	changed := make(map[string]time.Time)
	for _, p := range next {
		prev, ok := old[p.id]
		if !ok && p.mark.id == "" {
			continue
		}
		request := p.mark.id != "" && p.mark.until == 0 && p.state != "done" && (prev.mark.id != p.mark.id || prev.mark.until > 0 || prev.state != p.state)
		done := p.state == "done" && prev.state != "done" || ok && p.clear.state == "done" && p.clear.at > prev.clear.at && prev.state != "done"
		if request {
			m.feedback.requestAt = m.now
		}
		if done {
			m.feedback.completedAt = m.now
		}
		if request || done || ok && prev.status() != p.status() {
			changed[p.id] = m.now
		} else if at := m.feedback.changed[p.id]; m.fresh(at) {
			changed[p.id] = at
		}
	}
	m.feedback.changed = changed
}

func (m *model) fresh(at time.Time) bool {
	return !m.static && !at.IsZero() && m.now.Sub(at) < 2*time.Second
}

func (m *model) rowBackground(r row) string {
	if !r.hasChildren() && m.fresh(m.feedback.changed[r.id]) {
		return tint(hue(r.pane))
	}
	return mantle
}
