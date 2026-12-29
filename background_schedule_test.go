package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestWorkerSchedule(t *testing.T) {
	var s workerSchedule
	now := time.Now()
	inputs, results := [32]byte{1}, [32]byte{2}
	const base = 2 * time.Minute
	if !s.due(now, base, inputs) {
		t.Fatal("cold worker delayed")
	}
	for _, minutes := range []int{2, 4, 8, 8} {
		s.record(now, inputs, results, true)
		delay := time.Duration(minutes) * time.Minute
		if s.due(now.Add(delay-time.Second), base, inputs) || !s.due(now.Add(delay), base, inputs) {
			t.Fatalf("expected %d minutes after unchanged pass", minutes)
		}
		now = now.Add(delay)
	}
	changed := [32]byte{3}
	if s.due(s.last.Add(time.Minute), base, changed) || !s.due(s.last.Add(base), base, changed) {
		t.Fatal("workspace change did not respect minimum interval")
	}
	s.record(now, changed, results, true)
	if s.idle != 0 {
		t.Fatal("workspace change did not reset cadence")
	}
	s.record(now, changed, results, true)
	s.record(now, changed, [32]byte{4}, true)
	if s.idle != 0 {
		t.Fatal("new results did not reset cadence")
	}
	s.record(now, changed, results, true)
	s.record(now, changed, results, true)
	s.record(now, changed, results, false)
	if !s.due(now.Add(base), base, changed) || s.due(now.Add(time.Minute), base, changed) {
		t.Fatal("failed refresh should retry at base interval")
	}
	for _, tc := range []struct{ configured, want time.Duration }{{15 * time.Second, 2 * time.Minute}, {5 * time.Minute, 5 * time.Minute}, {12 * time.Minute, 12 * time.Minute}} {
		if workerInterval(tc.configured, 0) != tc.want || workerInterval(tc.configured, 2) != max(tc.want, 8*time.Minute) {
			t.Fatal(tc)
		}
	}
}

func TestWorkerIdlePolling(t *testing.T) {
	start := time.Now()
	var s workerSchedule
	var passes []time.Duration
	for elapsed := time.Duration(0); elapsed < 15*time.Minute; elapsed += 15 * time.Second {
		now := start.Add(elapsed)
		if s.due(now, 2*time.Minute, [32]byte{1}) {
			passes = append(passes, elapsed)
			s.record(now, [32]byte{1}, [32]byte{2}, true)
		}
	}
	if !slices.Equal(passes, []time.Duration{0, 2 * time.Minute, 6 * time.Minute, 14 * time.Minute}) {
		t.Fatal(passes)
	}
}

func TestWorkerActivityInputs(t *testing.T) {
	c := pullConfig{scope: "workspace", origin: "one"}
	a := workerInputs(c, "pane")
	c.origin = "two"
	if workerInputs(c, "pane") != a || workerInputs(c, "changed") == a {
		t.Fatal("workspace focus or activity")
	}
	c.scope = "current"
	a = workerInputs(c, "pane")
	c.origin = "three"
	if workerInputs(c, "pane") == a {
		t.Fatal("current pane scope")
	}
}

func TestWorkerResultsStableAndSensitive(t *testing.T) {
	m := pullFixture()
	m.trees.branches = []worktree{readyBranch(1), readyBranch(2)}
	m.trees.items = []worktree{{path: "/a", head: "abc"}}
	last := m.workerResults()
	slices.Reverse(m.pr.items)
	slices.Reverse(m.trees.branches)
	m.pr.items[0].Change = "new comment"
	m.pr.stamp = time.Now()
	if last != m.workerResults() {
		t.Fatal("order or transient display state counted as work")
	}
	for _, change := range []func(){
		func() { m.pr.items[0].Checks.Pending++ },
		func() { m.pr.items[0].ReviewDecision = "APPROVED" },
		func() { m.trees.branches[0].head = "new" },
		func() { m.trees.items[0].dirty = true },
		func() { m.pr.items = nil },
	} {
		change()
		next := m.workerResults()
		if next == last {
			t.Fatal("missed change")
		}
		last = next
	}
}

func TestWorkerIgnoresTransientOpenPRActivity(t *testing.T) {
	m := newModel(false)
	m.trees.items = []worktree{{path: "/repo", open: 1, blocked: activePRFiles}}
	before := m.workerResults()
	item := &m.trees.items[0]
	item.activity = "Open in process"
	item.blocked = "Ignored files"
	item.ignored = "build/"
	if m.workerResults() != before {
		t.Fatal("transient activity on a protected checkout changed the schedule")
	}
	item.open = 0
	if m.workerResults() == before {
		t.Fatal("missed closed PR")
	}
}

func TestWorkerIdleCheckoutWake(t *testing.T) {
	m := newModel(false)
	path, dir := t.TempDir(), t.TempDir()
	for _, name := range []string{"index", "HEAD"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	stamp, ok := inspectionStamp(path, dir)
	if !ok {
		t.Fatal("missing stamp")
	}
	m.trees.items = []worktree{{path: path}}
	m.trees.worker = &inspectionCache{rows: map[string]inspection{path: {dir: dir, stamp: stamp}}}
	if m.checkoutChanged() {
		t.Fatal("unchanged checkout woke worker")
	}
	then := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "index"), then, then); err != nil {
		t.Fatal(err)
	}
	if !m.checkoutChanged() {
		t.Fatal("missed Git index change")
	}
}
