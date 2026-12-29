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

func TestDashboardReusesOnlyBlockers(t *testing.T) {
	replies, path := testWorkerSocket(t)
	ctx := context.Background()
	root, dir := t.TempDir(), t.TempDir()
	for _, name := range []string{"index", "HEAD"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	stamp, ok := inspectionStamp(root, dir)
	if !ok {
		t.Fatal("missing stamp")
	}
	base := worktree{path: root, root: "/repo", head: "abc", branch: "topic", repo: "org/app"}
	now := time.Now()
	v := inspection{item: base, at: now.Add(-time.Minute), due: now.Add(time.Minute), stamp: stamp, dir: dir}
	publish := func() { replies.publishBlockers("account", map[string]inspection{root: v}) }
	load := func(token string, item worktree) worktree {
		dashboardInspection(path, token)(&item, ctx)
		return item
	}
	miss := func(token string, item worktree) {
		t.Helper()
		// A real Git inspection on this non-repository reports status unavailable.
		got := load(token, item)
		if !got.fileCheck.IsZero() || got.blocked != "Git status unavailable" {
			t.Fatalf("expected Git fallback, got %q", got.blocked)
		}
	}
	v.item.inspected = true
	publish()
	miss("account", base)
	v.item.blocked = "Ignored files"
	v.item.ignored = ".env\x00dist/"
	v.item.ignoredOK = true
	publish()
	miss("account", base)
	v.item.inspected, v.item.ignoredOK = false, false
	v.item.plan = ignoredPlan{uniqueEnv: true, blockedPath: ".env"}
	publish()
	got := load("account", base)
	if !got.fileCheck.Equal(v.at) || got.plan != v.item.plan || got.ignored != v.item.ignored || got.blocked != "Ignored files" {
		t.Fatal("lost ignored config evidence")
	}
	got.verified, got.integrated, got.merged, got.checkedPath, got.remoteHead = true, true, 1, root, got.head
	if got.eligible() || got.ignoredOK || got.inspected {
		t.Fatal("cached evidence authorized cleanup")
	}
	m := pullFixture()
	details := ansi.Strip(strings.Join(m.treeDetails(row{tree: &got, section: keepGroup}, 90, 30), "\n"))
	if !strings.Contains(details, "F8 to refresh") {
		t.Fatal("missing cached check timestamp")
	}
	miss("another-account", base)
	for _, change := range []func(*worktree){
		func(w *worktree) { w.head = "new" },
		func(w *worktree) { w.repo = "other/repo" },
		func(w *worktree) { w.branch = "other" },
		func(w *worktree) { w.root = "/elsewhere" },
	} {
		changed := base
		change(&changed)
		miss("account", changed)
	}
	v.item = base
	v.item.dirty = true
	v.item.blocked = "Local changes"
	publish()
	if got := load("account", base); got.fileCheck.IsZero() || !got.dirty || got.blocked != "Local changes" {
		t.Fatal("missing local edit blocker")
	}
	v.due = now.Add(-time.Second)
	publish()
	miss("account", base)
	v.due = now.Add(time.Minute)
	publish()
	then := now.Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "index"), then, then); err != nil {
		t.Fatal(err)
	}
	miss("account", base)
}

func TestSharedFileCheckCannotAuthorizeRemoval(t *testing.T) {
	candidate := readyBranch(1)
	candidate.branchOnly = false
	candidate.path = "/repo/linked"
	candidate.checkedPath = candidate.path
	candidate.inspected = true
	if !candidate.eligible() {
		t.Fatal("expected a clean removal candidate")
	}
	candidate.fileCheck = time.Now()
	if candidate.eligible() {
		t.Fatal("shared evidence survived a cleared blocker")
	}
}

func TestRejectInvalidFileBlockers(t *testing.T) {
	now := time.Now()
	for _, b := range []fileBlocker{
		{At: now},
		{Dirty: true, At: now.Add(time.Minute)},
		{Dirty: true, At: now.Add(-inspectionLimit)},
		{Ignored: "../outside", At: now},
		{Ignored: "ok\x00/absolute", At: now},
		{Ignored: "ok", BlockedPath: "../outside", At: now},
	} {
		var item worktree
		if b.apply(&item, now) || item.blocked != "" || !item.fileCheck.IsZero() {
			t.Fatal("accepted invalid file blocker", b)
		}
	}
}
