package main

import (
	"fmt"
	"slices"
	"strings"
)

// History timestamps have one-second resolution. Retain fingerprints at the
// boundary so a second request in the same second still appears next time.
func visitChanges(ps []pane, last string, now int64) ([]row, string) {
	stamp, boundary, _ := strings.Cut(last, ":")
	since := num(stamp)
	record := fmt.Sprintf("%d:", now)
	var changes []row
	seen := map[string]bool{}
	for _, p := range ps {
		if seen[p.id] {
			continue
		}
		seen[p.id] = true
		for _, e := range p.events {
			if e.change == "" {
				continue
			}
			if e.at == now {
				record += e.change + ","
			}
			if since > 0 && since <= now && e.at >= since && e.at <= now && !(e.at == since && strings.Contains(boundary, e.change+",")) {
				// Summarize the latest request or completion per pane, without
				// including repeats from before the last visit in its count.
				e.count = 1
				changes = append(changes, row{pane: p, kind: leaf, section: away, key: "away:" + p.id, history: e})
			}
			break
		}
	}
	slices.SortStableFunc(changes, func(a, b row) int { return int(b.history.at - a.history.at) })
	return changes, record
}

func (m *model) addRecap() {
	if !m.ready || m.err != nil && m.visitRecord == "" {
		return
	}
	if m.visitRecord == "" {
		m.recap, m.visitRecord = visitChanges(m.ps, m.visit, m.now.Unix())
	}
	if len(m.recap) == 0 || m.cur().input.Value() != "" {
		return
	}
	// Prefer the actionable pane row over a second copy of the same event.
	completedEvents := map[string]string{}
	for _, r := range m.list {
		if r.section == completed && r.kind == leaf && r.pr == nil {
			completedEvents[r.id] = r.completionEvent().change
		}
	}
	var visible []row
	for _, r := range m.recap {
		for _, p := range m.ps {
			if p.target() == r.target() && p.ownership == r.ownership {
				if r.history.kind == "done" {
					if completionExpired(m.now.Unix(), r.history.at, r.history.reason) {
						break
					}
					// A later completion in the same pane has a different fingerprint.
					if r.history.change != "" && completedEvents[p.id] == r.history.change {
						break
					}
				}
				r.pane = p
				visible = append(visible, r)
				break
			}
		}
	}
	// Preserve the normal order of live requests and working agents.
	at := 0
	for at < len(m.list) && m.list[at].section < away {
		at++
	}
	m.list = slices.Insert(m.list, at, visible...)
}
