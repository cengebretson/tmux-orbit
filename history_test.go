package main

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
	"time"
)

func TestRequestPriorityAndCounts(t *testing.T) {
	ps := queue()
	if got := nextRequest(ps, "%5"); got != ps[3].target() {
		t.Fatal(got)
	}
	if got := nextRequest(ps[:3], ""); got != ps[2].target() {
		t.Fatal(got)
	}
	if got := nextRequest(append(ps[:1:1], ps[5:7]...), ""); got != "" {
		t.Fatal(got)
	}
	m := dashboard()
	m.Update(snapshot{panes: ps})
	if m.counts()[pending] != 4 {
		t.Fatal(m.counts())
	}
	m.jumpSection(completed)
	if m.selected().state != "done" {
		t.Fatal(m.selected().id)
	}
	p := ps[2]
	p.mark.updated = 100
	m.now = time.Unix(400, 0)
	if m.ageTone(p, muted) != peach {
		t.Fatal("five minutes")
	}
	m.now = time.Unix(1000, 0)
	if m.ageTone(p, muted) != red || m.ageTone(ps[5], muted) != muted {
		t.Fatal("urgency")
	}
}

func TestGroupedHistorySearchAndTime(t *testing.T) {
	m := dashboard()
	m.now = time.Unix(10000, 0)
	p := pane{id: "%44", sname: "dev", wname: "worker", agent: "Codex", project: "EX-12", state: "done", events: []event{
		{at: 9800, kind: "done", label: "Task completed", count: 1},
		{at: 6500, kind: "input", label: "Requested input", reason: "approve", count: 2, repeats: []int64{6300}},
		{at: 5500, kind: "blocked", label: "Blocked", count: 1},
	}}
	link := p
	link.sname = "alt"
	m.Update(snapshot{panes: []pane{p, link}})
	m.changeView(recent)
	if len(m.list) != 3 || m.counts()[recent] != 3 || m.canManageMarker() {
		t.Fatal("history duplicated or actionable")
	}
	for q, n := range map[string]int{"#input EX-12": 1, "/alt": 3, "@codex approve": 1, "#review": 0} {
		if got := len(historyRows(m.ps, q, 0)); got != n {
			t.Fatal(q, got)
		}
	}
	m.move(1)
	if !strings.Contains(ansi.Strip(m.View().Content), "Requested input ×2") {
		t.Fatal("group missing")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF4})
	if len(m.list) != 2 || m.list[1].history.count != 1 {
		t.Fatal("range included old events")
	}
}

func TestPinnedWorkingAndNewRequests(t *testing.T) {
	m := dashboard()
	m.ps[1].favorite = true
	m.changeView(overview)
	m.jumpSection(inProgress)
	if m.selected().section != pinnedAgents {
		t.Fatal("missing pinned worker")
	}
	key := m.selected().key
	m.toggleSection(m.cur().index, true)
	m.jumpSection(inProgress)
	if m.selected().key != key {
		t.Fatal("pinned click")
	}
	ps := append(m.ps, pane{id: "%91", state: "input", mark: marker{id: "new"}})
	m.Update(snapshot{panes: ps})
	if m.selected().key != key || m.totals[attention] != 1 || m.totals[inProgress] != 0 {
		t.Fatal("arrival moved focus or duplicated pinned agent")
	}
}

func TestPermissionHistory(t *testing.T) {
	events := timeline([]string{
		"2026-12-16 10:00:01  permission-finished cleared  input  source=codex  reason=permission_request  id=abc",
		"2026-12-16 10:00:00  marked  input  source=codex  reason=permission_request  id=abc",
	})
	if len(events) != 2 || events[0].title() != "Permission prompt closed" || events[1].title() != "Permission requested" {
		t.Fatal(events)
	}
	for _, e := range events {
		if e.detail() != "" || e.reason != "permission_request" {
			t.Fatal("retain the raw reason for search without repeating it in the UI", e)
		}
	}
	p := pane{id: "%1", state: "input", mark: marker{reason: "permission_request"}, events: events}
	if p.requestReason() != "Permission requested" || len(historyRows([]pane{p}, "permission_request", 0)) != 2 {
		t.Fatal("active or historical permission lookup failed")
	}
	p.events = nil
	p.clear = receipt{123, "input", "permission_request"}
	if got := p.retainedEvents(); len(got) != 1 || got[0].title() != "Permission prompt closed" || got[0].detail() != "" {
		t.Fatal("permission receipt fallback", got)
	}
}

func TestHistorySearchAcrossLinks(t *testing.T) {
	ps := fixture()[1:]
	for i := range ps {
		ps[i].events = []event{{at: 1100, kind: "done", label: "Completed"}, {at: 1000, kind: "input", label: "Work request"}}
	}
	for _, q := range []string{"work", "/work", "#done work", "@codex work"} {
		rows := historyRows(ps, q, 0)
		want := 2
		if q == "#done work" {
			want = 1
		}
		if len(rows) != want || rows[0].session != "$2" {
			t.Errorf("%q did not resolve the secondary link exactly once per event", q)
		}
	}
}

func TestSameSecondHistoryFocus(t *testing.T) {
	p := pane{id: "%1", events: timeline([]string{
		"2026-12-16 10:00:00  marked  review  source=codex  reason=ready  id=abc",
		"2026-12-16 10:00:00  ack cleared  review  source=codex  reason=ready  id=def",
		"2026-12-16 10:00:00  marked  review  source=codex  reason=ready  id=def",
	})}
	m := newModel(false)
	m.now = time.Date(2026, 12, 16, 10, 1, 0, 0, time.Local)
	m.Update(snapshot{panes: []pane{p}})
	m.changeView(recent)
	m.move(2)
	m.Update(snapshot{panes: []pane{p}})
	if len(m.list) != 3 || m.cur().index != 2 {
		t.Fatalf("focus moved to %d on unchanged snapshot", m.cur().index)
	}
}

func TestRollingHistory(t *testing.T) {
	now := time.Date(2026, 12, 16, 13, 30, 0, 0, time.Local).Unix()
	entry := func(at int64, reason string) string {
		return time.Unix(at, 0).Format("2006-01-02 15:04:05") + "  marked  input  source=codex  reason=" + reason + "  id=x"
	}
	f := make([]string, len(fields))
	f[0], f[1], f[2] = "$0", "@1", "%3"
	hour := now / 3600
	bucket := func(h int64, entries ...string) {
		f[len(fields)-1-dayBuckets+int(h%dayBuckets)] = fmt.Sprint(h) + ":" + strings.Join(entries, "\x1f") + "\x1f"
	}
	for i := 0; i < 8; i++ {
		f[22+i] = entry(now-int64(i), fmt.Sprint(i))
	}
	bucket(hour, entry(now-10, "older"), entry(now-9, "newer"))
	bucket(hour-24, entry(now-historyDay-1, "expired"), entry(now-historyDay, "boundary"))
	bucket(hour-26, entry(now-15, "reused"))
	raw := strings.Join(f, "\t")
	ps := parseAt(raw, now)
	if len(ps) != 1 || len(ps[0].events) != 11 {
		t.Fatal(ps)
	}
	for i, want := range []string{"newer", "older", "boundary"} {
		if ps[0].events[i+8].reason != want {
			t.Fatal(ps[0].events)
		}
	}
	if len(historyRows(ps, "#input older", now-historyDay)) != 1 || len(parseAt(raw, now+1)[0].events) != 10 {
		t.Fatal("search or expiry")
	}
	if len(parseAt(raw, now+historyDay+1)[0].events) != 0 {
		t.Fatal("stale recent slots")
	}
}

func TestCompletionCounterAndAge(t *testing.T) {
	m := dashboard()
	m.now = time.Unix(100000, 0)
	shell := pane{id: "%1", state: "done", mark: marker{updated: 96400, reason: "command_finished"}}
	agent := pane{id: "%2", state: "done", mark: marker{updated: 56800, reason: "response_ready"}}
	cleared := pane{id: "%3", clear: receipt{99999, "done", "response_ready"}, events: []event{{at: 92800, kind: "done", reason: "response_ready", change: "first"}}}
	live := pane{id: "%4", state: "done", mark: marker{updated: 96401, reason: "command_finished"}}
	m.ps = []pane{shell, agent, cleared, live}
	m.changeView(overview)
	stats, _ := m.counters(100, 0, 0, 0)
	if !strings.Contains(ansi.Strip(stats), "1 done") || m.totals[completed] != 2 {
		t.Fatal(stats, m.totals)
	}
	m.jumpSection(completed)
	if m.selected().id != live.id {
		t.Fatal("Done should jump to the unexpired marker")
	}
	var ids []string
	for _, r := range m.list {
		if r.section != completed {
			continue
		}
		ids = append(ids, r.id)
		if r.id == cleared.id && !strings.Contains(ansi.Strip(m.overviewLine(r, 84, false, m.columns(84))), "2h") {
			t.Fatal("age used the clear timestamp")
		}
	}
	if strings.Join(ids, ",") != "%4,%3" {
		t.Fatal(ids)
	}
	m.now = m.now.Add(time.Second)
	stats, _ = m.counters(100, 0, 0, 0)
	if strings.Contains(ansi.Strip(stats), "done") {
		t.Fatal(stats)
	}
}

func TestHistoryAndRecapLocation(t *testing.T) {
	m := dashboard()
	m.orbitSymbols, m.plain = true, false
	r := row{kind: leaf, section: away, pane: pane{agent: "Codex", sname: "tools", wname: "editor", index: "2"}, history: event{label: "Task completed", reason: "response_ready", kind: "done", at: 990}}
	m.list = []row{r}
	for _, tab := range []int{recent, overview} {
		m.tab = tab
		line := ansi.Strip(m.historyLine(r, 100, false, m.columns(100)))
		if !strings.Contains(line, m.previewLocation(r.pane, 0)) || !strings.Contains(line, "Task completed") || strings.Contains(line, "Response ready") {
			t.Fatal(line)
		}
	}
	r.history.reason = "Tests passed"
	if r.history.detail() != "Tests passed" {
		t.Fatal("specific outcome suppressed")
	}
}

func TestSmartEmptySectionNames(t *testing.T) {
	m := newModel(false)
	m.pr.provider = "custom"
	for section, name := range map[overviewSection]string{attention: "Needs you", inProgress: "In progress", completed: "Completed & ready"} {
		m.jumpSection(section)
		if m.notice != "No items in "+name {
			t.Fatal(m.notice)
		}
	}
}
