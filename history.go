package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const dayBuckets = 25
const historyDay = 24 * 3600

// The eight newest entries remain in the original slots. Each additional
// bucket is an epoch hour followed by displaced records, oldest first.
func dayTimeline(latest, archive []string, now int64) []event {
	entries := latest[:len(latest):len(latest)]
	for hour := now / 3600; hour >= now/3600-24; hour-- {
		slot := int(hour % dayBuckets)
		if slot < 0 || slot >= len(archive) {
			continue
		}
		epoch, body, ok := strings.Cut(archive[slot], ":")
		if !ok || num(epoch) != hour {
			continue
		}
		records := strings.Split(body, "\x1f")
		for i := len(records) - 1; i >= 0; i-- {
			if records[i] != "" {
				entries = append(entries, safe(records[i]))
			}
		}
	}
	return timelineSince(entries, now-historyDay)
}

var historyHours = [...]int64{24, 1, 3, 6, 12}

func (m *model) historyCutoff() int64 {
	return m.now.Unix() - 3600*historyHours[m.historyRange]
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
			if len(query.words) > 0 && !query.matchesText(p, e.label, e.kind, e.reason, readable(e.reason)) {
				continue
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
				e.repeats = e.repeats[:e.count-1]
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
	if e.label == "Task completed" && e.reason == "response_ready" {
		return ""
	}
	reason := readable(e.reason)
	if reason == e.label || e.reason == "permission_request" && e.label == permissionClosed {
		return ""
	}
	return reason
}

// Surface matches on metadata that is normally only in the pane preview.
func (q searchQuery) historyContext(r row) string {
	e := r.history
	var extra []string
	for _, f := range q.filters {
		if f.prefix == '#' && !strings.Contains(strings.ToLower(e.label), f.value) {
			extra = append(extra, "#"+e.kind)
			break
		}
	}
	for _, word := range q.words {
		visible := false
		for _, s := range []string{e.label, e.detail(), r.agent, r.sname, r.wname, strings.Join(extra, " ")} {
			if q.contains(strings.ToLower(s), word) {
				visible = true
				break
			}
		}
		if visible {
			continue
		}
		for _, s := range []string{e.kind, e.reason, r.project, r.task, r.label, r.command, r.id, r.path} {
			if q.contains(strings.ToLower(s), word) {
				extra = append(extra, s)
				break
			}
		}
	}
	return strings.Join(extra, " · ")
}

func (m *model) historyLine(r row, w int, on bool, cols listColumns) string {
	query := m.rowSearch(r.pane)
	e := r.history
	bg := m.rowBackground(r)
	if on {
		bg = surface
	} else if r.key == m.hoverKey {
		bg = tint(blue)
	}
	left := paint(fmt.Sprintf(" %4s  ", m.elapsed(e.at)), muted, bg, false)
	if w >= 66 {
		left += query.highlight(padded(m.identity(r.pane), cols.agent)+"  ", text, bg, on, '@')
	}
	if w >= 48 {
		width := min(cols.historyLocation, w/3)
		left += query.highlight(padded(m.previewLocation(r.pane, width), width)+"  ", muted, bg, false, '/')
	}
	left += query.highlight(e.title(), hue(pane{state: e.kind}), bg, on, '#')
	if hint := query.historyContext(r); hint != "" {
		left += query.highlight(" · "+hint, muted, bg, false, '#')
	}
	if s := e.detail(); s != "" {
		left += query.highlight(" · "+s, muted, bg, false)
	}
	return m.roundedRow(fill(left, w-2, bg), bg, mantle)
}

func (e event) timestamp() string { return time.Unix(e.at, 0).Local().Format("Jan 2 15:04:05") }
