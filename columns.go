package main

import (
	"strings"

	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Measure the filtered list once so scrolling and selection keep the same stops.
type listColumns struct {
	historyLocation                                          int
	multiSession                                             bool
	sessionCount, completion                                 int
	index, number, description, agent, status, age, location int
}

func (m *model) columns(w int) listColumns {
	c := listColumns{index: 1, number: 1}
	var windowName, paneName int
	if m.tab == overview {
		for _, p := range m.ps {
			if p.session != m.ps[0].session {
				c.multiSession = true
				break
			}
		}
	}
	for _, r := range m.list {
		if r.kind == session {
			c.sessionCount = max(c.sessionCount, len(quantity(r.count, "window")))
			continue
		}
		if m.tab == workspace {
			c.index = max(c.index, l.Width(r.index))
			c.number = max(c.number, l.Width(r.number))
			if r.kind == window {
				windowName = max(windowName, l.Width(r.wname))
			} else {
				paneName = max(paneName, l.Width(first(r.label, r.command)))
			}
			if !r.hasBadge() {
				continue
			}
		}
		label, age, _ := m.badge(r.pane)
		name := r.agent
		if m.tab == recent || m.tab == overview && r.section == away {
			c.historyLocation = max(c.historyLocation, l.Width(m.previewLocation(r.pane, 0)))
		}
		switch m.tab {
		case workspace:
			if w < 54 {
				label = r.status()
			}
		case overview:
			name = m.identity(r.pane)
			c.location = max(c.location, l.Width(r.location()))
			if r.section == completed && !r.overviewItem() {
				c.completion = max(c.completion, l.Width(m.completionWindow(r.pane, c.multiSession, 0)))
				label, _, _ = m.badge(pane{state: "done"})
				age = m.elapsed(completionTime(r.pane))
			}
		case recent:
			name = m.identity(r.pane)
		}
		c.agent = max(c.agent, l.Width(name))
		c.status = max(c.status, l.Width(label))
		c.age = max(c.age, l.Width(age))
	}
	// Include branch, index and marker cells before each name.
	stop := max(7+c.index+windowName, 9+c.number+paneName)
	c.description = min(stop+l.Width(m.icon(" ")), w/3)
	c.location = min(c.location, w/3)
	c.agent = min(c.agent, 12)
	if c.multiSession {
		c.completion = min(c.completion, w*2/5, 36)
	} else {
		c.completion = min(c.completion, w/4, 18)
	}
	return c
}

func padded(s string, width int) string {
	s = ansi.Truncate(s, width, "…")
	return s + strings.Repeat(" ", max(0, width-l.Width(s)))
}

func (c listColumns) timing(status, age string, w int) string {
	if w < 52 || c.status+c.age > w/2 {
		return strings.TrimSpace(status + " " + age)
	}
	label := padded(status, c.status)
	if c.age == 0 {
		return label
	}
	return label + "  " + strings.Repeat(" ", max(0, c.age-l.Width(age))) + age
}
