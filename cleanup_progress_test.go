package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
	"time"
)

func TestCleanupNavigationAndStop(t *testing.T) {
	m := pullFixture()
	m.trees.active = true
	m.trees.branchMode = true
	m.trees.next = time.Now().Add(time.Hour)
	items := []worktree{readyBranch(1), readyBranch(2), readyBranch(3)}
	m.trees.branches = items
	m.rebuild()
	m.Update(ctrl('a'))
	m.previewBulk()
	if m.overlay == nil {
		t.Fatal("missing review")
	}
	m.Update(tea.WindowSizeMsg{Width: 145, Height: 36})
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'y'})
	if cmd == nil || m.busy || m.trees.run == nil || m.trees.marks != nil {
		t.Fatal("cleanup must run independently")
	}
	// Simulate completions without dispatching any removal.
	if m.startCleanup(bulkRun{targets: items}) != nil || m.requestTrees(true) != nil {
		t.Fatal("overlap")
	}
	m.Update(ctrl('a'))
	if m.trees.marks != nil {
		t.Fatal("selection unlocked")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF4})
	if m.trees.branchMode || !strings.Contains(ansi.Strip(m.render()), "Cleanup 1/3") {
		t.Fatal("navigation or progress")
	}
	m.Update(tea.PasteMsg{Content: "search"})
	if m.cur().input.Value() != "search" {
		t.Fatal("search blocked")
	}
	m.Update(bulkRun{targets: items, next: 1, completed: 1})
	if !strings.Contains(ansi.Strip(m.render()), "1 done") {
		t.Fatal("progress")
	}
	if _, cmd := m.Update(ctrl('c')); cmd != nil || !m.trees.stopping {
		t.Fatal("stop")
	}
	m.Update(bulkRun{targets: items, next: 2, completed: 1, failed: 1})
	if m.trees.run != nil || !strings.Contains(m.notice, "stopped with 1 left") || !m.trees.loading {
		t.Fatal(m.notice)
	}
}

func TestBranchActionGroups(t *testing.T) {
	m := pullFixture()
	m.trees.active, m.trees.branchMode = true, true
	ordinary := readyBranch(1)
	archive := readyBranch(2)
	archive.head = strings.Repeat("a", 40)
	archive.mergeOID = strings.Repeat("b", 40)
	archive.matchedChanges = true
	archive.integrated = false
	archive.localOnly = true
	m.trees.branches = []worktree{archive, ordinary}
	for q, count := range map[string]int{"#safe": 2, "#delete": 1, "#archive": 1, "#delete #archive": 0} {
		if rows := m.treeRows(q); len(rows) != count {
			t.Fatal(q, len(rows))
		}
	}
	for _, change := range []func(*worktree){
		func(t *worktree) { t.protected = true }, func(t *worktree) { t.ahead = 1 }, func(t *worktree) { t.open = 9 },
		func(t *worktree) { t.checkedPath = "/other" }, func(t *worktree) { t.remoteHead = "moved" }, func(t *worktree) { t.verified = false },
		func(t *worktree) { t.matchedChanges = false }, func(t *worktree) { t.pendingCheck = "Checking…" },
	} {
		b := archive
		change(&b)
		if b.eligible() {
			t.Fatal("unsafe branch", b.branch)
		}
	}
	clean := archive
	clean.branchOnly = false
	clean.path = "/tmp/demo"
	clean.checkedPath = clean.path
	if clean.eligible() {
		t.Fatal("uninspected checkout")
	}
	clean.inspected = true
	if !clean.checkoutOnly() || !clean.eligible() {
		t.Fatal("clean squash checkout")
	}
	clean.ignored = "los/media/"
	clean.blocked = "Ignored files"
	m.trees.branchMode = false
	m.trees.items = []worktree{clean}
	if len(m.treeRows("#media #review")) != 1 || len(m.treeRows("#safe")) != 0 {
		t.Fatal("media")
	}
}

func TestReviewFileFilter(t *testing.T) {
	m := pullFixture()
	m.trees.active = true
	item := readyBranch(1)
	item.branchOnly = false
	item.path = "/tmp/fixture"
	item.ignored = ".env"
	item.blocked = "Ignored files"
	dirty := item
	dirty.path += "-dirty"
	dirty.dirty = true
	m.trees.items = []worktree{item, dirty}
	rows := m.treeRows("#files")
	if len(rows) != 1 || rows[0].section != reviewGroup || rows[0].tree.eligible() || m.trees.summary.counts[reviewGroup] != 1 || m.trees.summary.counts[keepGroup] != 1 || m.trees.summary.dirty != 1 || m.trees.summary.files != 1 {
		t.Fatal(m.trees.summary)
	}
}

func TestCleanupCountsUseEffects(t *testing.T) {
	var b bulkRun
	for _, out := range []cleanupOutcome{
		skippedCleanup("Removed local branch"),
		failedCleanup("Archived local branch"),
		completedCleanup("Saved files"),
		{state: completedAction, branchDeleted: true, message: "ok"},
		{state: completedAction, branchArchived: true, message: "ok"},
		skippedCleanup("new PR").afterRemoval(),
	} {
		b.record(worktree{}, out)
	}
	if b.completed != 3 || b.partial != 1 || b.failed != 1 || b.skipped() != 1 || b.branchesDone != 1 || b.archived != 1 || b.treesDone != 1 {
		t.Fatal(b)
	}
}
