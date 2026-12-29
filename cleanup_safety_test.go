package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCleanupShortcutsAndSummary(t *testing.T) {
	m := pullFixture()
	m.trees.active = true
	m.trees.branchMode = true
	m.trees.next = time.Now().Add(time.Hour)
	m.trees.branches = []worktree{readyBranch(1), readyBranch(2), readyBranch(3)}
	m.trees.branches[2].protected = true
	m.rebuild()
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 32})
	if m.showCleanupSummary() {
		t.Fatal("unexpected idle toolbar")
	}
	if strings.Contains(ansi.Strip(m.render()), "[ ]") {
		t.Fatal("checkboxes outside selection mode")
	}
	before := len(m.list)
	m.Update(tea.PasteMsg{Content: "#"})
	if !m.showCleanupSummary() || len(m.list) != before {
		t.Fatal("filter prefix changed results")
	}
	for _, w := range []int{32, 62, 90, 160} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 32})
		line, hits := m.cleanupBar(m.pullNavWidth())
		if ansi.StringWidth(line) != m.pullNavWidth() || len(hits) < 5 || len(strings.Split(m.render(), "\n")) != m.h {
			t.Fatalf("bad layout %d %q", w, ansi.Strip(line))
		}
	}
	_, hits := m.cleanupBar(m.pullNavWidth())
	click := func(i int) {
		x := hits[i].start + 1
		if m.framed() {
			x += 3
		}
		m.Update(tea.MouseClickMsg{X: x, Y: m.bodyY() - 1, Button: tea.MouseLeft})
	}
	click(4)
	if len(m.list) != 1 || m.selected().section != protectedGroup {
		t.Fatal("protected filter")
	}
	click(4)
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	if len(m.trees.marks) != 1 {
		t.Fatal("space should start selection")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.Update(ctrl('a'))
	if len(m.trees.marks) != 2 {
		t.Fatal("select eligible only")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.cur().input.SetValue("#")
	click(5)
	if len(m.trees.marks) != 2 || m.cur().input.Value() != "#safe" {
		t.Fatal("select safe")
	}
	bar, actions := m.cleanupBar(m.pullNavWidth())
	if len(actions) != 1 || !strings.Contains(ansi.Strip(bar), "2 selected") {
		t.Fatal(bar)
	}
	hits = actions
	click(0)
	if m.overlay == nil || len(m.overlay.targets) != 2 || m.busy {
		t.Fatal("require review")
	}
}

func TestIgnoredEvidence(t *testing.T) {
	m := pullFixture()
	for name, want := range map[string]string{"node_modules/": "#generated", "build/.env.test": "#config", "dist/key.PEM": "#config", "coverage/\x00unknown": "#review", "cache/\x00.NPMRC": "#config"} {
		item := readyBranch(1)
		item.branchOnly = false
		item.ignored = name
		item.blocked = "Ignored files"
		r := m.assessedRow(&item)
		if item.eligible() || !r.treeMatches([]string{want}, m.now) {
			t.Errorf("%s %s", name, r.summary)
		}
	}
}

func TestRewrittenHistoryAndHiddenEdits(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatal(err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-b", "main")
	git("commit", "--allow-empty", "-m", "initial")
	git("switch", "-c", "feature")
	write("file", "one")
	git("add", "file")
	git("commit", "-m", "work")
	tip := git("rev-parse", "HEAD")
	git("switch", "main")
	write("other", "two")
	git("add", "other")
	git("commit", "-m", "unrelated")
	git("merge", "--squash", "feature")
	git("commit", "-m", "squash")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	item := readyBranch(1)
	item.head = tip
	item.root = dir
	item.mergeOID = git("rev-parse", "HEAD")
	items := []worktree{item}
	scanPlan{}.ancestryChecker(context.Background())(&items[0])
	if !items[0].matchedChanges || !items[0].eligible() || !items[0].archiveOnly() {
		t.Fatal("squash evidence must require an archive")
	}
	m := newModel(false)
	m.trees.branches = items
	plan := m.scanPlan(false)
	if !plan.matches[items[0].mergePair()] || len(m.scanPlan(true).matches) != 0 {
		t.Fatal("incorrect merge cache scope")
	}
	git("update-ref", "refs/remotes/origin/main", "HEAD^")
	if plan.sameMergedFiles(context.Background(), &items[0]) {
		t.Fatal("cached comparison survived a base rewind")
	}
	write("file", "different")
	git("commit", "-am", "different")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	items[0].mergeOID = git("rev-parse", "HEAD")
	plan.ancestryChecker(context.Background())(&items[0])
	if items[0].matchedChanges || items[0].eligible() {
		t.Fatal("changed blob")
	}
	git("update-index", "--assume-unchanged", "file")
	write("file", "local")
	checkout := worktree{path: dir}
	checkout.inspect(context.Background())
	if checkout.blocked != "Hidden index entries" || checkout.headMoved <= 0 {
		t.Fatalf("hidden edit: %+v", checkout)
	}
}

func TestInspectMergedNeverSelects(t *testing.T) {
	m := pullFixture()
	m.trees.active = true
	m.trees.next = time.Now().Add(time.Hour)
	item := readyBranch(0)
	item.branchOnly = false
	item.path = "/tmp/sample"
	item.ignored = ".env"
	item.blocked = "Ignored files"
	m.trees.items = []worktree{item, item, item}
	m.trees.items[1].open = 44
	m.trees.items[2].dirty = true
	m.rebuild()
	m.cur().input.SetValue("#")
	bar, hits := m.cleanupBar(m.pullNavWidth())
	if !strings.Contains(ansi.Strip(bar), "Inspect merged 1") {
		t.Fatal(ansi.Strip(bar))
	}
	m.cleanupClick(hits[len(hits)-1].start)
	if m.cur().input.Value() != "#inspect" || len(m.list) != 1 || m.selected().section != reviewGroup {
		t.Fatal("unsafe inspection filter")
	}
	m.Update(ctrl('a'))
	if len(m.trees.marks) != 0 || m.overlay != nil || m.busy {
		t.Fatal("inspection enabled removal")
	}
}

func TestSelectionBarSize(t *testing.T) {
	m := pullFixture()
	m.trees.active, m.trees.unified = true, true
	m.trees.marks = map[string]worktree{"x": {path: "/a"}, "y": {path: "/b"}}
	m.trees.summary.paths = "/a\x00/b"
	m.trees.overviewSize = overviewSize{paths: m.trees.summary.paths, kib: map[string]int64{"/a": 1024, "/b": 2048}}
	bar, hits := m.cleanupBar(80)
	if !strings.Contains(ansi.Strip(bar), "3.0 MiB") || len(hits) != 1 || hits[0].end != 80 {
		t.Fatal(bar, hits)
	}
	delete(m.trees.overviewSize.kib, "/b")
	bar, _ = m.cleanupBar(80)
	if strings.Contains(ansi.Strip(bar), "MiB") {
		t.Fatal("partial total", bar)
	}
}
