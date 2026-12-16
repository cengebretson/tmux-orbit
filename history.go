package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/sahilm/fuzzy"
)

var historyHours = [...]int64{0, 1, 3, 6, 12, 24}

func (m *model) historyCutoff() int64 {
	if h := historyHours[m.historyRange]; h > 0 {
		return m.now.Unix() - 3600*h
	}
	return 0
}

func (p pane) retainedEvents() []event {
	events := p.events
	if len(events) == 0 && p.clear.at > 0 {
		label := "Cleared · " + p.clear.state
		if p.clear.state == "input" && p.clear.reason == "permission_request" {
			label = permissionClosed
		}
		events = []event{{at: p.clear.at, label: label, kind: p.clear.state, reason: p.clear.reason, count: 1}}
	}
	return events
}

func historyRows(ps []pane, q string, cutoff int64) []row {
	query := parseSearch(q)
	term := query.term
	// A linked session can match the query for only a subset of events.
	type occurrence struct {
		paneID string
		index  int
	}
	seen := map[occurrence]bool{}
	var out []row
	for _, p := range ps {
		for i, e := range p.retainedEvents() {
			id := occurrence{p.id, i}
			if seen[id] || e.at < cutoff || !query.matches(p, &e) {
				continue
			}
			if term != "" {
				haystack := strings.Join([]string{e.label, e.kind, e.reason, readable(e.reason), p.location(), p.agent, p.command, p.project, p.task, p.path, p.label, p.id}, " ")
				if len(fuzzy.Find(term, []string{haystack})) == 0 {
					continue
				}
			}
			seen[id] = true
			// Anchor grouped events to the oldest occurrence so a repeat keeps focus.
			anchor := e.at
			if n := len(e.repeats); n > 0 {
				anchor = e.repeats[n-1]
				e.count = 1
				for _, at := range e.repeats {
					if at >= cutoff {
						e.count++
					}
				}
			}
			key := fmt.Sprintf("%s/%d/%s/%s/%q", p.id, anchor, e.kind, e.label, e.reason)
			out = append(out, row{pane: p, kind: leaf, key: key, history: e})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].history.at > out[j].history.at })
	// tmux records whole seconds. Number ties from the oldest so a new
	// occurrence at the front doesn't steal the current selection.
	ties := make(map[string]int)
	for i := len(out) - 1; i >= 0; i-- {
		key := out[i].key
		if n := ties[key]; n > 0 {
			out[i].key = fmt.Sprintf("%s/%d", key, n)
		}
		ties[key]++
	}
	return out
}

func (e event) title() string {
	if e.count > 1 {
		return fmt.Sprintf("%s ×%d", e.label, e.count)
	}
	return e.label
}

func (e event) detail() string {
	reason := readable(e.reason)
	if reason == e.label || e.reason == "permission_request" && e.label == permissionClosed {
		return ""
	}
	return reason
}

func (m *model) historyLine(r row, w int, on bool, cols listColumns) string {
	e := r.history
	bg := m.rowBackground(r)
	if on {
		bg = surface
	} else if r.key == m.hoverKey {
		bg = tint(blue)
	}
	left := paint(fmt.Sprintf(" %4s  ", m.elapsed(e.at)), muted, bg, false)
	if w >= 66 {
		left += m.highlight(padded(m.identity(r.pane), cols.agent)+"  ", text, bg, on)
	}
	if w >= 48 {
		left += m.highlight(padded(r.location(), min(cols.location, w/4))+"  ", muted, bg, false)
	}
	left += m.highlight(e.title(), hue(pane{state: e.kind}), bg, on)
	if s := e.detail(); s != "" {
		left += m.highlight(" · "+s, muted, bg, false)
	}
	return m.roundedRow(fill(left, w-2, bg), bg, mantle)
}

func (e event) timestamp() string { return time.Unix(e.at, 0).Local().Format("Jan 2 15:04:05") }
