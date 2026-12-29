package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestNextPullActions(t *testing.T) {
	const base = "https://github.com/org/app/pull/42"
	p := pullRequest{Repository: "org/app", Number: 42, URL: base, ForReview: true, HasMergeConflicts: true, ReviewerThreads: 1, DiscussionID: "812", Checks: checkSummary{Failed: 2}}
	actions := p.nextActions()
	if len(actions) != 4 || !p.matches("#action #reviews #failing #conflict #threads !#ready") {
		t.Fatal(actions)
	}
	for i, suffix := range []string{"/files", "/conflicts", "/checks", "#discussion_r812"} {
		if got := p.actionURL(actions[i].key); got != base+suffix {
			t.Fatal(got)
		}
	}
	p.ForReview = false
	p.ReviewDecision = "CHANGES_REQUESTED"
	if p.nextActions()[0].key != "pr-conflict" || p.actionURL("pr-feedback") != base || p.actionURL("pr-files") != "" {
		t.Fatal("role changed")
	}
	p.DiscussionID = "bad#anchor"
	if p.actionURL("pr-thread") != base+"/files" {
		t.Fatal("unsafe fragment")
	}
	p.URL = "https://example.invalid/review/42"
	if p.actionURL("pr-checks") != p.URL {
		t.Fatal("changed custom URL")
	}
	p.Checks.Failed = 0
	if p.actionURL("pr-checks") != "" {
		t.Fatal("obsolete action survived")
	}
}

func TestMergeActionRequiresCompleteSnapshot(t *testing.T) {
	p := pullRequest{ReviewDecision: "APPROVED", MergeStateStatus: "CLEAN", Checks: checkSummary{Rollup: "SUCCESS", Passed: 1}}
	if !p.matches("#action #ready #approved") || p.nextActions()[0].key != "pr-ready" {
		t.Fatal("missing merge action")
	}
	for _, change := range []func(*pullRequest){
		func(p *pullRequest) { p.IsDraft = true }, func(p *pullRequest) { p.ForReview = true },
		func(p *pullRequest) { p.Checks.Rollup = "FAILURE" }, func(p *pullRequest) { p.Checks.Rollup = "" },
		func(p *pullRequest) { p.Checks.Partial = true }, func(p *pullRequest) { p.Incomplete = true },
		func(p *pullRequest) { p.Checks.Failed = 1 }, func(p *pullRequest) { p.Checks.Pending = 1 },
		func(p *pullRequest) { p.ReviewerThreads = 1 }, func(p *pullRequest) { p.CopilotUnresolved = 1 },
		func(p *pullRequest) { p.MergeStateStatus = "BLOCKED" }, func(p *pullRequest) { p.Checks.Passed = 0 },
		func(p *pullRequest) { p.HasMergeConflicts = true }, func(p *pullRequest) { p.ReviewDecision = "REVIEW_REQUIRED" },
	} {
		q := p
		change(&q)
		if q.matches("#ready") {
			t.Fatalf("unsafe ready %+v", q)
		}
	}
	m := newModel(false)
	for _, v := range []pullUpdate{
		{data: pullData{warning: "Refresh incomplete", items: []pullRequest{p}}},
		{data: pullData{stamp: time.Now(), items: []pullRequest{p}}, next: func() tea.Msg { return nil }},
	} {
		m.Update(v)
		if len(m.pullRows("#ready")) != 0 {
			t.Fatal("refresh pending")
		}
	}
}

func TestPRActionControls(t *testing.T) {
	m := pullFixture()
	p := m.selected().pr
	p.URL = "https://github.com/org/app/pull/42"
	p.Checks.Failed = 1
	m.rebuild()
	if !strings.Contains(ansi.Strip(m.render()), "Inspect CI checks") {
		t.Fatal("preview lacks next step")
	}
	_, cmd := m.Update(ctrl('g'))
	if cmd == nil {
		t.Fatal("no shortcut")
	}
	// Inspect the command without launching a browser.
	m.Update(ctrl('k'))
	if m.overlay == nil || m.overlay.options[0].key != "pr-checks" || m.overlay.options[1].key != "pr-thread" {
		t.Fatal("missing secondary action")
	}
	m = smartFixture()
	for i, r := range m.list {
		if r.pr != nil && r.pr.Number == 42 {
			m.move(i)
			_, cmd = m.Update(ctrl('g'))
			if cmd == nil {
				t.Fatal("overview shortcut")
			}
			return
		}
	}
	t.Fatal("missing overview PR")
}
