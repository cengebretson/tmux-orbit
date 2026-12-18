package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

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
	initial := startTreeScan(treeUpdate{items: []worktree{item}, branches: []worktree{branch}}, true, client, func(t *worktree, _ context.Context) { t.dirty = true; t.blocked = "Local changes" })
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
	initial := startTreeScan(treeUpdate{items: []worktree{{path: "/demo"}}, branches: []worktree{branch}}, true, func() graphQuery { return treeResponse("abc", "OPEN") }, func(*worktree, context.Context) {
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
