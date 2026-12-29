package main

import (
	"context"
	"encoding/json"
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

func TestWorktreeSwitch(t *testing.T) {
	m := pullFixture()
	m.Update(tea.PasteMsg{Content: "#threads"})
	key := m.selected().key
	m.trees.next = time.Now().Add(time.Hour)
	m.trees.items = []worktree{
		{repo: "org/app", path: "/tmp/one", branch: "fix", open: 42},
		{repo: "org/app", path: "/tmp/two", branch: "demo", head: "abc", merged: 5, assessment: assessment{verified: true, integrated: true, remoteHead: "gone"}},
		{repo: "org/app", path: "/tmp/three", branch: "other", blocked: "Local changes"},
		{repo: "org/app", path: "/tmp/four", branch: "test"},
	}
	toggle := tea.KeyPressMsg{Code: tea.KeyF4}
	m.standalone = true
	m.Update(toggle)
	if !m.treeView() || len(m.list) != 4 || m.cur().input.Value() != "" {
		t.Fatal("switch")
	}
	for _, label := range []string{"Active", "Ready to remove", "Keep", "Needs review", "F4"} {
		if !strings.Contains(ansi.Strip(m.render()), label) {
			t.Fatal(label)
		}
	}
	m.Update(tea.PasteMsg{Content: "app"})
	m.Update(toggle)
	m.Update(toggle)
	if m.selected().key != key || m.cur().input.Value() != "#threads" {
		t.Fatal("PR state lost")
	}
	m.Update(toggle)
	if m.selected().tree.branch != "demo" || m.cur().input.Value() != "app" {
		t.Fatal("worktree state lost")
	}
	m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	if m.overlay == nil {
		t.Fatal("no actions")
	}
	m.Update(tea.PasteMsg{Content: "keep branch"})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.overlay == nil || m.overlay.key != "tree-remove" || !strings.Contains(ansi.Strip(m.render()), "/tmp/two") {
		t.Fatal("no confirmation")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.busy || m.overlay != nil {
		t.Fatal("cancel")
	}
	m.treeAction("tree-delete")
	m.ps = append(m.ps, pane{id: "%88", path: "/tmp/two/src"})
	m.Update(treeUpdate{items: m.trees.items})
	if m.overlay != nil || m.selected().summary != "In use" {
		t.Fatal("live pane did not cancel")
	}
	for _, plain := range []bool{false, true} {
		m.plain = plain
		for _, width := range []int{32, 52, 99, 120, 174} {
			m.Update(tea.WindowSizeMsg{Width: width, Height: 26})
			for _, preview := range []bool{true, false} {
				m.preview = preview
				out := m.render()
				if l.Width(out) != width || l.Height(out) != 26 {
					t.Fatalf("size %d %d", width, l.Width(out))
				}
			}
		}
	}
}

func treeResponse(head, state string) graphQuery {
	return func(_ context.Context, _ string, vars map[string]any, out any) error {
		if _, ok := vars["after"]; ok {
			return json.Unmarshal([]byte(`{"repository":{"open":{"nodes":[],"pageInfo":{"hasNextPage":false}}}}`), out)
		}
		return json.Unmarshal([]byte(fmt.Sprintf(`{"repository":{"open":{"nodes":[],"pageInfo":{"hasNextPage":false}},"defaultBranchRef":{"name":"main"},"r0":null,"b0":{"nodes":[{"baseRefName":"main","number":7,"state":%q,"headRefName":%q,"headRefOid":%q,"headRepository":{"nameWithOwner":"org/app"}}]}}}`, state, vars["b0"], head)), out)
	}
}

func TestWorktreeCleanup(t *testing.T) {
	ctx := context.Background()
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(string(out), err)
		}
	}
	git("init", "-q", "-b", "main")
	git("-c", "user.name=Example", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-qm", "initial")
	git("remote", "add", "origin", "https://github.com/org/app.git")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	linked, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(linked, "demo tree")
	git("worktree", "add", "-qb", "demo", path)
	m := pullFixture()
	m.pr.provider = "custom"
	m.ps = []pane{{path: root}, {path: path}}
	scan := m.requestTrees(true)().(treeUpdate)
	for scan.next != nil {
		scan = scan.next().(treeUpdate)
	}
	if len(scan.items) != 1 {
		t.Fatal(scan)
	}
	item := scan.items[0]
	if item.path != path || item.root != root || item.blocked != "" || item.repo != "org/app" {
		t.Fatal(item)
	}
	pr := pullRequest{Repository: "org/app", Branch: "demo"}
	if d := localPullDetail(ctx, root, pr); !d.linked || d.worktree != path || d.state != "Clean" {
		t.Fatalf("unexpected local context %+v", d)
	}
	pr.HeadRepository = "other/app"
	if d := localPullDetail(ctx, root, pr); d.worktree != "" {
		t.Fatal("wrong fork")
	}
	merged := treeResponse(item.head, "MERGED")
	verifyBranches(ctx, scan.branches, merged, nil)
	attachBranches(scan.items, scan.branches)
	item = scan.items[0]
	if !item.eligible() {
		t.Fatal("batch assessment not eligible", item)
	}
	if item.merged != 7 {
		t.Fatal(item)
	}
	busy := func(context.Context, string) bool { return true }
	free := func(context.Context, string) bool { return false }
	for _, do := range []graphQuery{nil, treeResponse("other", "MERGED"), treeResponse(item.head, "OPEN")} {
		if !strings.HasPrefix(cleanTree(ctx, item, true, do, free).message, "Cleanup blocked") {
			t.Fatal("unsafe merge")
		}
	}
	if !strings.HasPrefix(cleanTree(ctx, item, true, merged, busy).message, "Cleanup blocked") {
		t.Fatal("active pane")
	}
	git("worktree", "lock", path)
	if !strings.HasPrefix(cleanTree(ctx, item, true, merged, free).message, "Cleanup blocked") {
		t.Fatal("locked")
	}
	git("worktree", "unlock", path)
	for _, filename := range []string{"local", "ignored"} {
		git("config", "core.excludesFile", filepath.Join(root, "exclude"))
		if err := os.WriteFile(filepath.Join(root, "exclude"), []byte("ignored\n"), 0600); err != nil {
			t.Fatal(err)
		}
		f := filepath.Join(path, filename)
		if err := os.WriteFile(f, []byte("keep"), 0600); err != nil {
			t.Fatal(err)
		}
		fresh, err := linkedTrees(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		fresh[0].inspect(ctx)
		attachBranches(fresh, scan.branches)
		if fresh[0].eligible() || fresh[0].merged != 7 || filename == "ignored" && fresh[0].ignored != "ignored" {
			t.Fatal("lost independent file and merge evidence", fresh)
		}
		if filename == "local" {
			info := inspectProject(1, path, true)().(repository)
			if info.origin != "org/app" || info.branch != "demo" || !info.linked || info.state != "Local changes" {
				t.Fatal(info)
			}
		}
		if !strings.HasPrefix(cleanTree(ctx, item, true, merged, free).message, "Cleanup blocked") {
			t.Fatal(filename)
		}
		if err := os.Remove(f); err != nil {
			t.Fatal(err)
		}
	}
	if got := cleanTree(ctx, item, false, merged, free).message; got != "Removed worktree · kept local branch" {
		t.Fatal(got)
	}
	git("worktree", "add", "-q", path, "demo")
	// A replacement checkout must be reviewed again even at the same commit.
	stale := item
	stale.headMoved--
	if got := cleanTree(ctx, stale, true, merged, free).message; !strings.HasPrefix(string(got), "Cleanup blocked") {
		t.Fatal(got)
	}
	item.inspect(ctx)
	// A PR opened between removing the checkout and deleting its branch.
	changed := func(c context.Context, q string, vars map[string]any, out any) error {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return treeResponse(item.head, "OPEN")(c, q, vars, out)
		}
		return merged(c, q, vars, out)
	}
	if got := cleanTree(ctx, item, true, changed, free); got.state != partialAction || !got.treeRemoved || got.branchDeleted {
		t.Fatal(got)
	}
	git("worktree", "add", "-q", path, "demo")
	item.inspect(ctx)
	if got := cleanTree(ctx, item, true, merged, free); !got.treeRemoved || !got.branchDeleted || got.state != completedAction {
		t.Fatal(got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("still present")
	}
	if _, err := treeGit(ctx, root, "show-ref", "--verify", "refs/heads/demo"); err == nil {
		t.Fatal("branch remains")
	}
	git("status", "--short")
}
