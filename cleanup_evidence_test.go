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
)

func TestIndependentAncestryAndRetainedTip(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root, path := filepath.Join(dir, "repo"), filepath.Join(dir, "linked")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatal(string(out), err)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-qb", "main")
	git("commit", "--allow-empty", "-qm", "start")
	git("remote", "add", "origin", "https://github.com/org/app.git")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	base := git("rev-parse", "HEAD")
	git("worktree", "add", "-qb", "topic", path)
	ctx := context.Background()
	remote := base
	lookup := func(_ context.Context, _ string, vars map[string]any, out any) error {
		return json.Unmarshal([]byte(fmt.Sprintf(`{"repository":{"open":{"nodes":[],"pageInfo":{"hasNextPage":false}},"defaultBranchRef":{"name":"main","target":{"oid":%q}},"r0":{"target":{"oid":%q}},"b0":{"nodes":[]}}}`, base, remote)), out)
	}
	scan := func() worktree {
		bs, err := localBranches(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		verifyBranches(ctx, bs, lookup, nil)
		items, err := linkedTrees(ctx, root)
		if err != nil || len(items) != 1 {
			t.Fatal(err)
		}
		items[0].inspect(ctx)
		attachBranches(items, bs)
		return items[0]
	}
	item := scan()
	if !item.contained() || !item.eligible() || item.checkoutOnly() {
		t.Fatal("default tip not recognized", item)
	}
	original := base
	base = strings.Repeat("e", 40)
	if scan().eligible() {
		t.Fatal("missing default object treated as proof")
	}
	base = original
	git("-C", path, "commit", "--allow-empty", "-qm", "local")
	item = scan()
	if !item.eligible() || !item.checkoutOnly() || item.contained() {
		t.Fatal("local tip", item)
	}
	m := pullFixture()
	m.trees.active = true
	m.list = []row{{key: "test", tree: &item, section: readyGroup}}
	m.cur().index = 0
	if !m.list[0].treeMatches([]string{"#manual"}, m.now) || m.list[0].treeMatches([]string{"#contained"}, m.now) {
		t.Fatal("manual filter")
	}
	m.selectReady(true)
	if len(m.trees.marks) != 0 {
		t.Fatal("selected local commit in bulk")
	}
	m.selectReady(false)
	if len(m.trees.marks) != 1 {
		t.Fatal("individual selection unavailable")
	}
	free := func(context.Context, string) bool { return false }
	blocked := func(branch bool) {
		if out := cleanTree(ctx, item, branch, lookup, free).message; !strings.HasPrefix(string(out), "Cleanup blocked") {
			t.Fatal(out)
		}
	}
	blocked(true)
	remote = strings.Repeat("d", 40)
	blocked(false)
	remote = base
	if err := os.WriteFile(filepath.Join(path, "note"), []byte("save"), 0600); err != nil {
		t.Fatal(err)
	}
	blocked(false)
	if err := os.Remove(filepath.Join(path, "note")); err != nil {
		t.Fatal(err)
	}
	if out := cleanTree(ctx, item, false, lookup, free).message; out != "Removed worktree · kept local branch" || git("rev-parse", "topic") != item.head {
		t.Fatal(out)
	}
	bs, err := localBranches(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	verifyBranches(ctx, bs, lookup, nil)
	for _, b := range bs {
		if b.eligible() {
			t.Fatal("local or protected branch eligible", b)
		}
	}
	git("branch", "integrated", base)
	bs, err = localBranches(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range bs {
		if b.branch != "integrated" {
			continue
		}
		b.verify(ctx, lookup)
		if !b.eligible() || !b.contained() {
			t.Fatal("integrated branch missing evidence")
		}
		base = strings.Repeat("f", 40)
		if out := cleanTree(ctx, b, false, lookup, free).message; !strings.HasPrefix(string(out), "Cleanup blocked") {
			t.Fatal(out)
		}
		base = original
		if out := cleanTree(ctx, b, false, lookup, free).message; out != "Removed local branch" {
			t.Fatal(out)
		}
		return
	}
	t.Fatal("missing test branch")
}
