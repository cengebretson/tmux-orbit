package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBackgroundOptIn(t *testing.T) {
	opts := map[string]string{"@orbit-pr-provider": "github", "pid": "13"}
	if parsePullConfig(opts, "").backgroundServer != "" {
		t.Fatal("enabled by default")
	}
	opts["@orbit-background"] = "on"
	if parsePullConfig(opts, "").backgroundServer != "13" {
		t.Fatal("missing server")
	}
	opts["@orbit-pr-provider"] = "custom"
	if parsePullConfig(opts, "").backgroundServer != "" {
		t.Fatal("custom command in background")
	}
}

func TestCachedWorktreePreviewDuringScan(t *testing.T) {
	m := pullFixture()
	m.trees.active, m.trees.loading = true, true
	item := worktree{root: "/repo", path: "/linked", branch: "feat", head: "abc", blocked: "Checking…"}
	m.trees.items = []worktree{item}
	m.trees.hints = scanHints{m.now, map[string]scanHint{hintID(item): {m.now, readyGroup, "Merged #1"}}}
	m.rebuild()
	if !strings.Contains(m.render(), "Cached at") {
		t.Fatal("missing cached preview during inspection")
	}
}

func TestCachedAssessmentIsDisplayOnly(t *testing.T) {
	now := time.Now()
	item := worktree{root: "/repo", path: "/linked", branch: "feat", head: "abc", blocked: "Checking…"}
	saved := item
	saved.checkedPath = item.path
	hints := scanHints{now, map[string]scanHint{hintID(saved): {now, readyGroup, "Merged #1"}, "bad": {now, -1, "x"}, "ansi": {now, readyGroup, "\033[31mx"}}}
	path := filepath.Join(t.TempDir(), "new", "cache")
	if err := savePrivateCache(path, hints); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("cache permissions")
	}
	if hintPath("1", "secret") == hintPath("2", "secret") || hintPath("1", "secret") == hintPath("1", "other") || strings.Contains(hintPath("1", "secret"), "secret") {
		t.Fatal("cache scope")
	}
	m := newModel(false)
	m.trees.loading = true
	m.trees.hints = loadHints(path, now)
	r := m.assessedRow(&item)
	if len(m.trees.hints.Rows) != 1 || r.summary != "~ Merged #1" || item.eligible() || m.startCleanup(bulkRun{targets: []worktree{item}}) != nil {
		t.Fatal("cached evidence bypassed inspection or missing label")
	}
	m.pr.items = []pullRequest{{Repository: "org/app", Branch: item.branch, Number: 14}}
	item.repo = "org/app"
	m.trees.hints.Rows[hintID(item)] = scanHint{now, readyGroup, "Merged #1"}
	if got := m.assessedRow(&item); got.section != activeGroup {
		t.Fatal("cached result hid a PR")
	}
	item.repo = ""
	item.head = "changed"
	if _, ok := m.cachedAssessment(&item); ok {
		t.Fatal("changed tip")
	}
	item.head = "abc"
	item.dirty = true
	if _, ok := m.cachedAssessment(&item); ok {
		t.Fatal("fresh changes hidden")
	}
	item.dirty = false
	m.trees.loading = false
	if _, ok := m.cachedAssessment(&item); ok {
		t.Fatal("hint survived scan")
	}
	if len(loadHints(path, now.Add(16*time.Minute)).Rows) != 0 || len(loadHints(path, now.Add(-time.Second)).Rows) != 0 {
		t.Fatal("stale or future cache")
	}
}

func TestIncrementalBackgroundInspection(t *testing.T) {
	root := t.TempDir()
	dir := t.TempDir()
	for _, file := range []string{"index", "HEAD"} {
		if err := os.WriteFile(filepath.Join(dir, file), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	stamp, ok := inspectionStamp(root, dir)
	if !ok {
		t.Fatal("no stamp")
	}
	base := worktree{path: root, branch: "topic", head: "tip"}
	cached := base
	cached.marker = "previous"
	c := inspectionCache{rows: map[string]inspection{}}
	check := func(item worktree, age time.Duration, want bool) {
		t.Helper()
		c.rows[root] = inspection{item: cached, at: time.Now().Add(-age), dir: dir, stamp: stamp, due: time.Now().Add(time.Minute)}
		c.inspect(&item, context.Background())
		if (item.marker == "previous") != want {
			t.Fatal("unexpected reuse", item.head, age)
		}
	}
	check(base, time.Minute, true)
	check(base, 11*time.Minute, false)
	moved := base
	moved.head = "other"
	check(moved, time.Minute, false)
	then := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "index"), then, then); err != nil {
		t.Fatal(err)
	}
	check(base, time.Minute, false)
}
