package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func verifyBranches(ctx context.Context, items []worktree, do graphQuery, report func(int, worktree)) {
	scanPlan{full: true}.verifyBranches(ctx, items, do, report)
}

func TestProcessSnapshotPrecedesFileInspection(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("ORBIT_DOCKER", "0")
	t.Setenv("ORBIT_STACK_HOOK", "")
	t.Setenv("SNAPSHOT", filepath.Join(dir, "done"))
	// A second checkout really is open and must stay blocked.
	if err := os.WriteFile(filepath.Join(dir, "lsof"), []byte("#!/bin/sh\nprintf 'n/repo/b/file\\n'\n: > \"$SNAPSHOT\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	initial := treeUpdate{items: []worktree{{root: "/repo", path: "/repo/a"}, {root: "/repo", path: "/repo/b"}}}
	u := scanPlan{}.start(initial, false, nil, func(item *worktree, _ context.Context) {
		if _, err := os.Stat(os.Getenv("SNAPSHOT")); err != nil {
			t.Error("Git started before process snapshot")
		}
	})
	for u.next != nil {
		u = u.next().(treeUpdate)
	}
	if u.items[0].activity != "" || u.items[1].activity != "Open in process" {
		t.Fatal("incorrect process activity", u.items)
	}
}

func TestTreeScanStreamsLocalResultsBeforeGitHub(t *testing.T) {
	gate := make(chan struct{})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := func() graphQuery {
		select {
		case <-gate:
		case <-ctx.Done():
		}
		return treeResponse("abc", "OPEN")
	}
	branch := worktree{branchOnly: true, root: "/repo", repo: "org/app", branch: "feature", head: "abc", assessment: assessment{checkedPath: "/demo"}}
	item := branch
	item.branchOnly = false
	item.path = "/demo"
	initial := scanPlan{full: true}.start(treeUpdate{items: []worktree{item}, branches: []worktree{branch}}, true, client, func(t *worktree, _ context.Context) { t.dirty = true; t.blocked = "Local changes" })
	m := pullFixture()
	m.trees.active = true
	m.trees.loading = true
	m.Update(initial)
	if m.selected().section != checkingGroup {
		t.Fatal("expected initial pending group")
	}
	partial := initial.next().(treeUpdate)
	m.Update(partial)
	if partial.next == nil || !m.trees.loading || m.selected().section != keepGroup || !strings.Contains(ansi.Strip(m.render()), "Files 1/1") {
		t.Fatal("did not show local changes during GitHub request")
	}
	if initial.items[0].dirty {
		t.Fatal("mutated initial snapshot")
	}
	close(gate)
	final := partial.next().(treeUpdate)
	for final.next != nil {
		final = final.next().(treeUpdate)
	}
	m.Update(final)
	if m.trees.loading || m.trees.items[0].open != 7 || !m.trees.items[0].dirty || partial.items[0].open != 0 {
		t.Fatal("incorrect snapshot merge")
	}
}

func TestTreeScanStreamsBranchesBeforeFiles(t *testing.T) {
	gate := make(chan struct{})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	branch := worktree{branchOnly: true, root: "/repo", repo: "org/app", branch: "feature", head: "abc"}
	initial := scanPlan{full: true}.start(treeUpdate{items: []worktree{{path: "/demo"}}, branches: []worktree{branch}}, true, func() graphQuery { return treeResponse("abc", "OPEN") }, func(*worktree, context.Context) {
		select {
		case <-gate:
		case <-ctx.Done():
		}
	})
	partial := initial.next().(treeUpdate)
	if partial.next == nil || partial.branches[0].open != 7 || partial.items[0].blocked != "Checking…" {
		t.Fatal("branch waited for file inspection")
	}
	close(gate)
	for partial.next != nil {
		partial = partial.next().(treeUpdate)
	}
	if partial.items[0].blocked != "Checkout changed" {
		t.Fatal("missing checkout guard")
	}
}

func TestPartialScanKeepsRemovalLocked(t *testing.T) {
	m := pullFixture()
	m.trees.active, m.trees.branchMode, m.trees.loading = true, true, true
	m.trees.branches = []worktree{readyBranch(1), readyBranch(2)}
	m.trees.branches[1].pendingCheck = "Ancestry…"
	m.rebuild()
	if len(m.treeRows("#safe")) != 1 || m.trees.branches[1].eligible() {
		t.Fatal("pending item eligible")
	}
	m.Update(ctrl('a'))
	m.treeAction("tree-branch")
	if m.overlay != nil || m.trees.marks != nil || m.busy {
		t.Fatal("partial scan enabled removal")
	}
}

func TestScanPriorityAndOpenPRGuard(t *testing.T) {
	m := newModel(false)
	m.trees.items = []worktree{{path: "/unchanged", head: "a"}, {path: "/changed", head: "a"}, {path: "/pr", open: 1, branch: "pr"}}
	p := m.scanPlan(false)
	p.priority["/visible"] = -2
	u := treeUpdate{items: []worktree{{path: "/pr", branch: "pr"}, {path: "/unchanged", head: "a"}, {path: "/changed", head: "b"}, {path: "/visible"}}}
	p.order(u)
	for i, path := range []string{"/visible", "/changed", "/unchanged", "/pr"} {
		if u.items[i].path != path {
			t.Fatalf("position %d got %s", i, u.items[i].path)
		}
	}
	b := worktree{root: "/main", branch: "pr", head: "abc", open: 1, assessment: assessment{verified: true, prMatch: "Exact head", prTip: "abc", checkedPath: "/pr"}}
	key, ok := p.activeCheckout(b)
	if !ok || key != (activeCheckout{"/main", "/pr", "pr", "abc"}) {
		t.Fatal("missing exact PR")
	}
	if _, ok := m.scanPlan(true).activeCheckout(b); ok {
		t.Fatal("full scan skipped files")
	}
	b.verified = false
	if _, ok := p.activeCheckout(b); ok {
		t.Fatal("incomplete GitHub response")
	}
	b.verified = true
	b.head = "new"
	if _, ok := p.activeCheckout(b); ok {
		t.Fatal("PR tip moved")
	}
}

func TestScanPanePaths(t *testing.T) {
	paths := panePaths{"/work/tree/subdir", "/link"}
	if !paths.inUse("/work/tree") || !paths.inUse("/link") || paths.inUse("/work/tre") || !panePaths(nil).inUse("/work/other") {
		t.Fatal("pane path guard")
	}
}
