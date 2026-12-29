package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func readyBranch(i int) worktree {
	return worktree{root: "/tmp/repo", branch: fmt.Sprintf("feature/APP-%d-fix-login", i), head: "abc", repo: "org/repo", branchOnly: true, merged: i + 1, assessment: assessment{verified: true, integrated: true, base: "main", remoteHead: "gone"}}
}

func TestAssessmentGroupsAndFilters(t *testing.T) {
	m := pullFixture()
	m.trees.active = true
	m.trees.branchMode = true
	m.trees.next = time.Now().Add(time.Hour)
	items := make([]worktree, 11)
	for i := range items {
		items[i] = readyBranch(i)
	}
	items[1].protected = true
	items[2].ahead = 1
	items[3].integrated = false
	items[4].orphan = true
	items[4].merged = 0
	items[5].checkedPath = "/tmp/active"
	items[6].localOnly = true
	items[6].merged = 0
	items[7].remoteHead = "changed"
	items[8].verified = false
	items[9].open = 3
	items[10].verification = "Query failed"
	items[10].verified = false
	items[0].committed = m.now.Add(-31 * 24 * time.Hour).Unix()
	m.trees.branches = items
	for q, n := range map[string]int{"#safe": 1, "#safe #merged": 1, "#orphan": 1, "#active": 2, "#stale": 1, "#unpushed": 2, "#merged": 9, "#safe !#stale": 0, "#ignored": 0} {
		if got := len(m.treeRows(q)); got != n {
			t.Errorf("%s got %d want %d", q, got, n)
		}
	}
	m.rebuild()
	if m.selected().section != readyGroup {
		t.Fatal("ready group not first")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	if !m.list[0].folded || m.selected().tree != nil {
		t.Fatal("fold")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	if m.list[0].folded || m.selected().tree == nil {
		t.Fatal("unfold")
	}
	m.trees.branchMode = false
	tree := readyBranch(1)
	tree.branchOnly = false
	tree.path = "/tmp/repo/demo"
	tree.ignored = ".env\x00node_modules/"
	tree.blocked = "Ignored files"
	m.trees.items = []worktree{tree}
	m.rebuild()
	if m.selected().section != reviewGroup || len(m.treeRows("#ignored #merged")) != 1 || len(m.treeRows("#safe")) != 0 {
		t.Fatal("ignored merge")
	}
	preview := ansi.Strip(strings.Join(m.treeDetails(m.selected(), 64, 18), "\n"))
	for _, s := range []string{"config", ".env", "node_modules/", "Merged #2", "generated?"} {
		if !strings.Contains(preview, s) {
			t.Fatal(s)
		}
	}
	m.trees.items[0].dirty = true
	if len(m.treeRows("#dirty #ignored")) != 1 || m.treeRows("")[0].section != keepGroup {
		t.Fatal("mixed ignored and dirty")
	}
}

func TestBulkSelectionAndConfirmation(t *testing.T) {
	m := pullFixture()
	m.trees.active = true
	m.trees.branchMode = true
	m.trees.next = time.Now().Add(time.Hour)
	for i := range 216 {
		m.trees.branches = append(m.trees.branches, readyBranch(i))
	}
	m.trees.branches[1].protected = true
	m.trees.branches[2].checkedPath = "/checked"
	m.rebuild()
	m.treeAction("tree-mode")
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	if len(m.trees.marks) != 1 {
		t.Fatal("space")
	}
	m.Update(ctrl('a'))
	if len(m.trees.marks) != 214 {
		t.Fatal(len(m.trees.marks))
	}
	m.previewBulk()
	d := m.overlay
	if d == nil || len(d.targets) != 214 {
		t.Fatal("bulk preview")
	}
	m.Update(tea.KeyPressMsg{Code: 'y'})
	if m.busy || m.overlay == nil {
		t.Fatal("confirmed unseen entries")
	}
	for _, width := range []int{32, 70, 120, 172} {
		m.Update(tea.WindowSizeMsg{Width: width, Height: 32})
		out := m.render()
		if l.Width(out) != width || l.Height(out) != 32 {
			t.Fatal(width, l.Width(out), l.Height(out))
		}
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.overlay != nil || m.busy {
		t.Fatal("cancel")
	}
	m.Update(tea.PasteMsg{Content: "APP-12-fix"})
	m.previewBulk()
	if m.overlay != nil {
		t.Fatal("included hidden marks")
	}
	m.Update(ctrl('a'))
	if len(m.trees.marks) != 1 {
		t.Fatal("filtered selection")
	}
	m.previewBulk()
	if m.overlay == nil || !strings.Contains(ansi.Strip(m.render()), "APP-12-fix") {
		t.Fatal("wrong target")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.trees.marks != nil || !m.treeView() {
		t.Fatal("exit cleanup mode")
	}
}

func TestLocalBranchCleanupAndRecheck(t *testing.T) {
	ctx := context.Background()
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	git("config", "user.name", "Example")
	git("config", "user.email", "test@example.invalid")
	git("commit", "--allow-empty", "-qm", "base")
	git("remote", "add", "origin", "https://github.com/org/app.git")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	git("branch", "clean")
	git("branch", "parent")
	git("branch", "moved")
	git("branch", "special")
	git("branch", "new-checkout")
	git("config", "orbit.protectedBranch", "special")
	git("branch", "-q", "--track", "ahead", "origin/main")
	git("switch", "-q", "ahead")
	git("commit", "--allow-empty", "-qm", "local")
	git("switch", "-q", "main")
	items, err := localBranches(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	head := git("rev-parse", "HEAD")
	do := treeResponse(head, "MERGED")
	byName := map[string]worktree{}
	for _, v := range items {
		v.verify(ctx, do)
		byName[v.branch] = v
	}
	if byName["main"].eligible() || byName["special"].eligible() || !byName["clean"].eligible() || byName["ahead"].ahead != 1 || !byName["ahead"].localOnly {
		t.Fatal(byName)
	}
	// A new local dependent after review must keep its upstream.
	git("branch", "--track", "child", "parent")
	if !byName["parent"].eligible() {
		t.Fatal("fixture not eligible before tracking")
	}
	git("branch", "-f", "moved", "ahead")
	other := filepath.Join(t.TempDir(), "linked")
	git("worktree", "add", "-q", other, "new-checkout")
	run := bulkRun{targets: []worktree{byName["moved"], byName["new-checkout"], byName["parent"], byName["clean"]}, do: do}
	for run.next < len(run.targets) {
		run = run.step()().(bulkRun)
	}
	if run.completed != 1 || run.skipped() != 3 || git("rev-parse", "parent") != head {
		t.Fatal(run.completed)
	}
	if _, err := treeGit(ctx, dir, "show-ref", "--verify", "refs/heads/clean"); err == nil {
		t.Fatal("branch not deleted")
	}
	if git("rev-parse", "moved") == head {
		t.Fatal("changed branch lost")
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("worktree lost", err)
	}
	git("show-ref", "--verify", "refs/heads/new-checkout")
}
