package main

import (
	"errors"
	"testing"
)

func TestAckWaitsForSuccessfulRefresh(t *testing.T) {
	m := dashboard()
	stageSelected(m)
	due := m.queued[0].due
	m.Update(snapshot{err: errors.New("unavailable")})
	m.Update(pulse(due))
	if m.busy || len(m.queued) != 1 || len(m.dispatchableAcks()) != 0 {
		t.Fatal("dispatched acknowledgement while stale")
	}
	m.Update(snapshot{panes: m.ps})
	m.Update(pulse(due))
	if !m.busy || len(m.queued) != 0 {
		t.Fatal("did not resume valid acknowledgement after recovery")
	}
}

func TestRecoveryDropsReplacedAcknowledgement(t *testing.T) {
	m := dashboard()
	stageSelected(m)
	due := m.queued[0].due
	m.Update(snapshot{err: errors.New("unavailable")})
	ps := append([]pane(nil), m.ps...)
	ps[0].mark.id = "replacement"
	m.Update(snapshot{panes: ps})
	m.Update(pulse(due))
	requests := inboxRows(m.queuePanes(pending), pending)
	if m.busy || len(m.queued) != 0 || len(requests) != 1 || requests[0].mark.id != "replacement" {
		t.Fatal("recovery did not preserve replacement request")
	}
}

func TestPaletteCancelsOnExternalPinChange(t *testing.T) {
	m := dashboard()
	m.changeView(active)
	m.openAction("ctrl+k")
	if m.overlay == nil || !m.selected().running {
		t.Fatal("expected agent palette")
	}
	ps := append([]pane(nil), m.ps...)
	for i := range ps {
		if ps[i].id == m.selected().id {
			ps[i].favorite = true
		}
	}
	m.Update(snapshot{panes: ps})
	if m.overlay != nil || !m.selected().favorite {
		t.Fatal("stale Pin action after external pin")
	}
}

func TestDirectoryChangeInvalidatesHiddenBranch(t *testing.T) {
	m := dashboard()
	press(m, ctrl('p'))
	m.openAction("ctrl+k")
	ps := append([]pane(nil), m.ps...)
	ps[0].path = "/new"
	m.Update(snapshot{panes: ps})
	if m.overlay != nil || m.repo.branch != "" {
		t.Fatal("stale branch or palette after directory change")
	}
	for _, opt := range m.choices() {
		if opt.key == "copy-branch" {
			t.Fatal("offered previous directory's branch")
		}
	}
}

func TestScrolledCaptureFollowsReplacementPane(t *testing.T) {
	m := newModel(false)
	ps := fixture()[:1]
	m.Update(snapshot{panes: ps})
	m.move(1)
	if !m.selected().single {
		t.Fatal("expected single-pane window")
	}
	m.preview = true
	m.terminal = true
	m.offset = 2
	m.capture = "old pane"
	m.Update(snapshot{panes: ps})
	if m.capture == "" || m.offset != 2 {
		t.Fatal("lost scroll position on unchanged pane")
	}
	next := append([]pane(nil), ps...)
	next[0].id = "%99"
	m.Update(snapshot{panes: next})
	if m.selected().id != "%99" || m.capture != "" || m.offset != 0 || !m.capturing {
		t.Fatal("did not restart capture for replacement pane")
	}
}
