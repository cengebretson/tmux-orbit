package main

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
	"time"
)

func stageSelected(m *model) {
	r := m.selected()
	m.stageAck(action{r.id, r.mark.id, r.mark.until})
}

func TestQueueAdvanceUndo(t *testing.T) {
	m := dashboard()
	ps := append(queue(), m.ps[1])
	ps[len(ps)-1].id = "%99"
	m.Update(snapshot{panes: ps})
	m.move(0)
	stageSelected(m)
	if m.selected().id != "%4" || m.counts()[pending] != 3 {
		t.Fatal("did not advance")
	}
	stageSelected(m)
	if !strings.Contains(ansi.Strip(m.View().Content), "2 queued") {
		t.Fatal("missing queue count")
	}
	m.Update(snapshot{panes: ps})
	if m.selected().id != "%3" || m.counts()[pending] != 2 {
		t.Fatal("refresh restored linked request")
	}
	press(m, ctrl('z'))
	if !strings.Contains(ansi.Strip(m.View().Content), "Undo ack") {
		t.Fatal("remaining undo hint lost")
	}
	if m.selected().id != "%4" || m.counts()[pending] != 3 {
		t.Fatal("wrong undo order")
	}
	ps[4].mark.id = "new"
	m.Update(snapshot{panes: ps})
	if len(m.queued) != 0 || m.counts()[pending] != 4 {
		t.Fatal("replacement hidden")
	}
	m.move(m.cardCount() - 1)
	stageSelected(m)
	if m.selected().id != "%5" {
		t.Fatal("skipped remaining requests")
	}
	m.changeView(overview)
	m.move(0)
	stageSelected(m)
	m.changeView(active)
	press(m, ctrl('z'))
	if m.tab != overview || m.selected().id != "%5" {
		t.Fatal("lost overview target")
	}
}

func TestAckDeadline(t *testing.T) {
	m := dashboard()
	stageSelected(m)
	due := m.queued[0].due
	m.Update(pulse(due.Add(-time.Second)))
	if m.busy || len(m.queued) != 1 {
		t.Fatal("committed too soon")
	}
	_, cmd := m.Update(pulse(due))
	if !m.busy || len(m.queued) != 0 || cmd == nil {
		t.Fatal("ack not dispatched")
	}
}

func TestQuestionAndTimeline(t *testing.T) {
	m := dashboard()
	p := m.ps[0]
	p.state = "input"
	p.activity = "Which release should I test?"
	p.mark.reason = "input_required"
	p.events = timeline([]string{
		"2026-01-01 10:08:00  marked  input  source=a  reason=approve",
		"2026-01-01 10:05:00  marked  input  source=a  reason=approve",
		"2026-01-01 09:00:00  marked  input  source=a  reason=approve",
	})
	m.Update(snapshot{panes: []pane{p}})
	v := ansi.Strip(m.View().Content)
	if strings.Count(v, p.activity) != 2 || !strings.Contains(v, "Requested input ×2") || !strings.Contains(v, "Ctrl-E expand") {
		t.Fatal(v)
	}
	press(m, ctrl('e'))
	v = ansi.Strip(m.View().Content)
	if strings.Count(v, "Requested input") != 3 || !strings.Contains(v, "Ctrl-E collapse") {
		t.Fatal(v)
	}
	press(m, ctrl('e'))
	if !strings.Contains(ansi.Strip(m.View().Content), "×2") {
		t.Fatal("did not collapse")
	}
}
