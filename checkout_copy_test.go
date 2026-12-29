package main

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"encoding/json"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCheckoutOnly(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	ctx := context.Background()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root, path := filepath.Join(dir, "primary"), filepath.Join(dir, "linked")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	write := func(base, name, value string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(base, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-b", "main")
	git("remote", "add", "origin", "https://github.com/org/app.git")
	write(root, ".gitignore", ".env\n.extra\nnode_modules/\n*.mo\n")
	git("add", ".gitignore")
	git("commit", "-m", "initial")
	git("worktree", "add", "-b", "demo", path)
	write(path, "file", "test")
	git("-C", path, "add", "file")
	git("-C", path, "commit", "-m", "work")
	tip := git("rev-parse", "demo")
	git("merge", "--squash", "demo")
	git("commit", "-m", "squash")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	oid := git("rev-parse", "HEAD")
	do := func(_ context.Context, _ string, vars map[string]any, out any) error {
		if _, ok := vars["after"]; ok {
			return json.Unmarshal([]byte(`{"repository":{"open":{"nodes":[],"pageInfo":{"hasNextPage":false}}}}`), out)
		}
		return json.Unmarshal([]byte(fmt.Sprintf(`{"repository":{"open":{"nodes":[],"pageInfo":{"hasNextPage":false}},"defaultBranchRef":{"name":"main"},"r0":null,"b0":{"nodes":[{"baseRefName":"main","number":7,"state":"MERGED","headRefName":%q,"headRefOid":%q,"mergeCommit":{"oid":%q},"headRepository":{"nameWithOwner":"org/app"}}]}}}`, vars["b0"], tip, oid)), out)
	}
	write(root, ".env", "copy")
	write(path, ".env", "copy")
	deps := filepath.Join(path, "node_modules")
	if err := os.Mkdir(deps, 0700); err != nil {
		t.Fatal(err)
	}
	write(deps, "index.js", "generated")
	write(path, "catalog.mo", "compiled")
	items, err := linkedTrees(ctx, root)
	if err != nil || len(items) != 1 {
		t.Fatal(err, items)
	}
	items[0].inspect(ctx)
	branches, err := localBranches(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	verifyBranches(ctx, branches, do, nil)
	attachBranches(items, branches)
	item := items[0]
	if !item.checkoutOnly() || !item.eligible() || item.integrated {
		t.Fatal(item)
	}
	m := pullFixture()
	m.trees.active = true
	m.trees.next = time.Now().Add(time.Hour)
	m.trees.items = items
	m.rebuild()
	x := 3
	if m.framed() {
		x += 3
	}
	m.Update(tea.MouseClickMsg{X: x, Y: m.bodyY() + m.slots()[0].y, Button: tea.MouseLeft})
	if m.trees.marks != nil || strings.Contains(ansi.Strip(m.render()), "[ ]") {
		t.Fatal("invisible checkbox")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	if len(m.trees.marks) != 1 || !strings.Contains(ansi.Strip(m.render()), "[x]") {
		t.Fatal("checkbox")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.overlay == nil || len(m.overlay.targets) != 1 {
		t.Fatal("review")
	}
	lines, _ := m.overlay.bulkLines(180, 30)
	if !strings.Contains(strings.Join(lines, ""), ".env") || !strings.Contains(strings.Join(lines, ""), "node_modules/") || !strings.Contains(item.copyNotice(), "catalog.mo") {
		t.Fatal(lines)
	}
	free := func(context.Context, string) bool { return false }
	blocked := func(branch bool) {
		t.Helper()
		if out := cleanTree(ctx, item, branch, do, free).message; !strings.HasPrefix(string(out), "Cleanup blocked") {
			t.Fatal(out)
		}
	}
	blocked(true)
	write(deps, "data.sqlite", "local")
	blocked(false)
	if err := os.Remove(filepath.Join(deps, "data.sqlite")); err != nil {
		t.Fatal(err)
	}
	git("config", "--local", "orbit.disposable", "*.mo")
	blocked(false)
	git("config", "--local", "--add", "orbit.disposable", "node_modules/")
	write(root, ".env", "edit")
	changed := item
	changed.plan, _ = item.planIgnored(ctx)
	changed.ignoredOK = false
	if !changed.plan.uniqueEnv || m.assessedRow(&changed).section != keepGroup {
		t.Fatal("unique config must stay in Keep")
	}
	blocked(false)
	write(root, ".env", "copy")
	write(path, ".extra", "unknown")
	if _, ok := item.planIgnored(ctx); !ok || item.recheckIgnored(ctx) {
		t.Fatal("ignored list changed")
	}
	blocked(false)
	if err := os.Remove(filepath.Join(path, ".extra")); err != nil {
		t.Fatal(err)
	}
	if out := cleanTree(ctx, item, false, do, free).message; out != "Removed worktree · kept local branch" {
		t.Fatal(out)
	}
	if data, err := os.ReadFile(filepath.Join(root, ".env")); err != nil || string(data) != "copy" || git("rev-parse", "demo") != tip {
		t.Fatal("original or branch changed")
	}

	// Once the checkout is gone, the squash-merged branch may be archived.
	branches, err = localBranches(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	verifyBranches(ctx, branches, do, nil)
	var candidate worktree
	for _, b := range branches {
		if b.branch == "demo" {
			candidate = b
		}
	}
	if !candidate.eligible() || !candidate.archiveOnly() {
		t.Fatal(candidate)
	}
	m.trees.branchMode = true
	m.trees.branches = branches
	rows := m.treeRows("#archive")
	if len(rows) != 1 || rows[0].section != readyGroup || rows[0].summary != "Archive" {
		t.Fatal("archive filter")
	}
	review := dialog{targets: []worktree{candidate, readyBranch(4)}, size: "Local branches only", details: true}
	lines, _ = review.bulkLines(180, 32)
	if !strings.Contains(strings.Join(lines, " "), "archive 1 · delete 1") || !strings.Contains(strings.Join(lines, " "), candidate.archiveRef()) {
		t.Fatal(lines)
	}
	git("update-ref", candidate.archiveRef(), "main")
	if out := cleanTree(ctx, candidate, false, do, free).message; !strings.HasPrefix(string(out), "Git refused") || git("rev-parse", "demo") != tip {
		t.Fatal(out)
	}
	git("update-ref", "-d", candidate.archiveRef())
	git("branch", "-f", "demo", "main")
	if out := cleanTree(ctx, candidate, false, do, free).message; !strings.HasPrefix(string(out), "Cleanup blocked") {
		t.Fatal(out)
	}
	git("branch", "-f", "demo", tip)
	git("worktree", "add", path, "demo")
	if out := cleanTree(ctx, candidate, false, do, free).message; !strings.HasPrefix(string(out), "Cleanup blocked") {
		t.Fatal(out)
	}
	git("worktree", "remove", path)
	if out := cleanTree(ctx, candidate, false, do, free).message; !strings.HasPrefix(string(out), "Archived ") {
		t.Fatal(out)
	}
	if _, err := treeGit(ctx, root, "show-ref", "--verify", "refs/heads/demo"); err == nil {
		t.Fatal("active branch still present")
	}
	git("branch", "demo", candidate.archiveRef())
	if git("rev-parse", "demo") != tip {
		t.Fatal("archive did not restore exact tip")
	}
}
