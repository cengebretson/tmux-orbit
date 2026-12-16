package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCombinedFilters(t *testing.T) {
	p := pane{session: "$1", window: "@1", id: "%4", sname: "riskos", agent: "Claude", claimed: true, state: "blocked", task: "check login", events: []event{{kind: "input", label: "Requested input", at: 22}}}
	link := p
	link.sname, link.session = "other", "$2"
	ps := []pane{link, p}
	for _, query := range []string{"@claude #blocked /riskos", "#blo /riskos @cl login", "/riskos @CLAUDE #blocked"} {
		for _, tab := range []int{workspace, active, pending, overview} {
			found := rows(ps, tab, query, nil)
			if len(found) == 0 || found[0].session != p.session {
				t.Fatalf("tab %d query %q", tab, query)
			}
		}
	}
	if len(rows(ps, overview, "@claude #done /riskos", nil)) != 0 {
		t.Fatal("mismatched filter")
	}
	if got := historyRows(ps, "/riskos #input @claude login", 0); len(got) != 1 || got[0].session != p.session {
		t.Fatal("historical state or link mismatch")
	}
	if q := parseSearch("@claude /tmp/nested #literal"); q.term != "/tmp/nested #literal" {
		t.Fatal(q)
	}
	m := dashboard()
	m.Update(snapshot{panes: ps})
	m.changeView(overview)
	m.editSearch(tea.PasteMsg{Content: "@cl /riskos #bl"})
	if m.completion() != "ocked" {
		t.Fatal(m.completion())
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.cur().input.Value() != "@cl /riskos #blocked" || m.tab != overview {
		t.Fatal("tab replaced earlier filters")
	}
}

func TestVisitBoundaryAndRecap(t *testing.T) {
	now := time.Date(2026, 12, 16, 11, 0, 0, 0, time.Local)
	entry := func(id string) event {
		return timeline([]string{fmt.Sprintf("2026-12-16 11:00:00  marked  done  source=codex  reason=response_ready  id=%s", id)})[0]
	}
	p := fixture()[1]
	p.events = []event{entry("abc")}
	first, record := visitChanges([]pane{p}, "", now.Unix())
	if len(first) != 0 || strings.Contains(record, "response_ready") {
		t.Fatal("first visit should establish a private baseline")
	}
	if changes, _ := visitChanges([]pane{p}, record, now.Unix()); len(changes) != 0 {
		t.Fatal("replayed previous event")
	}
	p.events = []event{entry("def")}
	m := dashboard()
	m.now = now
	m.visit = record
	m.Update(snapshot{panes: []pane{p, p}})
	m.changeView(overview)
	if m.totals[away] != 1 || !strings.Contains(ansi.Strip(m.View().Content), "Since you were away") {
		t.Fatal("missing or duplicated same-second update")
	}
	for i, r := range m.list {
		if r.section == away {
			m.move(i)
		}
	}
	if m.canManageMarker() {
		t.Fatal("recap must not manage a live request")
	}
	m.openAction("ctrl+x")
	if m.overlay != nil {
		t.Fatal("destructive action on history")
	}
	if changes, _ := visitChanges(m.ps, m.visitRecord, now.Unix()+1); len(changes) != 0 {
		t.Fatal("repeat visit replayed an event")
	}
	p.ownership = ownershipID{4}
	m.Update(snapshot{panes: []pane{p}})
	if m.totals[away] != 0 {
		t.Fatal("recap followed another owner")
	}
}

func TestBackRequiresOriginalLinkedParent(t *testing.T) {
	ps := fixture()
	m := newModel(false)
	m.previous = ps[2].target()
	m.Update(snapshot{panes: ps[:2]})
	if cmd := press(m, tea.KeyPressMsg{Code: tea.KeyF5}); cmd != nil || m.returning {
		t.Fatal("redirected through different link")
	}
	m.Update(snapshot{panes: ps})
	m.openAction("ctrl+k")
	m.overlay.filterActions(tea.PasteMsg{Content: "jump back"})
	if cmd := press(m, tea.KeyPressMsg{Code: tea.KeyEnter}); cmd == nil || !m.returning {
		t.Fatal("palette did not return")
	}
}
