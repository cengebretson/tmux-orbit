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
)

func TestRecoveryRoundTrip(t *testing.T) {
	for _, changed := range []bool{false, true} {
		t.Run(fmt.Sprint(changed), func(t *testing.T) {
			ctx := context.Background()
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("HOME", dir)
			t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
			t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
			t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
			root, path := filepath.Join(dir, "primary"), filepath.Join(dir, "linked")
			if err = os.Mkdir(root, 0700); err != nil {
				t.Fatal(err)
			}
			git := func(args ...string) string {
				t.Helper()
				out, e := exec.Command("git", append([]string{"-C", root, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...).CombinedOutput()
				if e != nil {
					t.Fatal(e, string(out))
				}
				return strings.TrimSpace(string(out))
			}
			git("init", "-b", "main")
			git("remote", "add", "origin", "https://github.com/org/app.git")
			if err = os.WriteFile(filepath.Join(root, "file"), []byte("before"), 0600); err != nil {
				t.Fatal(err)
			}
			git("add", "file")
			git("commit", "-qm", "base")
			old := git("rev-parse", "HEAD")
			git("branch", "topic")
			git("commit", "--allow-empty", "-qm", "next")
			git("branch", "-f", "topic", "main")
			git("update-ref", "refs/remotes/origin/main", "HEAD")
			git("worktree", "add", path, "topic")
			head := git("rev-parse", "HEAD")
			calls := 0
			do := func(_ context.Context, _ string, vars map[string]any, out any) error {
				if _, ok := vars["after"]; ok {
					calls++
					if changed && calls == 3 {
						return json.Unmarshal([]byte(fmt.Sprintf(`{"repository":{"open":{"pageInfo":{"hasNextPage":false},"nodes":[{"number":4,"headRefName":"alias","baseRefName":"main","headRefOid":%q}]}}}`, head)), out)
					}
					return json.Unmarshal([]byte(`{"repository":{"open":{"pageInfo":{"hasNextPage":false},"nodes":[]}}}`), out)
				}
				return treeResponse(head, "MERGED")(ctx, "", vars, out)
			}
			bs, e := localBranches(ctx, root)
			if e != nil {
				t.Fatal(e)
			}
			verifyBranches(ctx, bs, do, nil)
			items, e := linkedTrees(ctx, root)
			if e != nil || len(items) != 1 {
				t.Fatal(e)
			}
			attachBranches(items, bs)
			item := items[0]
			item.inspect(ctx)
			if !item.bundleOK() {
				t.Fatal(item)
			}
			pins, err := logPins(ctx, item, root, "refs/heads/topic")
			if err != nil || pins == "" {
				t.Fatal("missing initial reflog pins", err)
			}
			if _, err := treeGitInput(ctx, root, pins, "update-ref", "--stdin"); err != nil {
				t.Fatal(err)
			}
			run := bulkRun{bundle: true, do: do, started: time.Now(), targets: items}
			free := func(context.Context, string) bool { return false }
			outcome := run.execute(ctx, item, free)
			run.recordStep(item, outcome, 1024)
			if run.historyFailed {
				t.Fatal("failed to save receipt")
			}
			if _, e := os.Stat(path); !os.IsNotExist(e) || run.backups != 1 {
				t.Fatal(outcome)
			}
			entries, e := recoveries(ctx, root)
			if e != nil {
				t.Fatal(e)
			}
			// A new dashboard can find only the records for this run, even
			// when another archive points at the very same commit.
			git("update-ref", "refs/orbit/archive/unrelated/"+head, head)
			m := newModel(false)
			m.trees.branches = bs
			m.Update(m.historyBrowser()())
			history := m.overlay
			if len(history.history) != 1 || !strings.Contains(history.history[0].Text, item.path) {
				t.Fatal(history.history)
			}
			m.historyKey(history, "enter")
			m.Update(m.historyKey(history, "R")())
			if len(m.overlay.records) != len(entries) {
				t.Fatal("restore scope", m.overlay.records)
			}
			for _, record := range m.overlay.records {
				if record.branch != "topic" {
					t.Fatal("unrelated archive")
				}
			}
			m.recoveryKey(m.overlay, "enter")
			if !m.overlay.confirm || m.trees.run != nil {
				t.Fatal("missing restore confirmation")
			}
			m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
			m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
			if m.overlay != history || !history.details {
				t.Fatal("lost receipt")
			}
			if changed {
				if outcome.state != partialAction || !outcome.treeRemoved || outcome.branchArchived || git("rev-parse", "topic") != head || len(entries) != 1 {
					t.Fatal(outcome, entries)
				}
				return
			}
			if len(entries) != 2 || !outcome.branchArchived || !outcome.treeRemoved || outcome.state != completedAction {
				t.Fatal(outcome, entries)
			}
			if !strings.Contains(git("for-each-ref", "--format=%(objectname)", "refs/orbit/recovery"), old) {
				t.Fatal("lost reflog")
			}
			if !strings.HasPrefix(entries[0].restore(ctx).message, "Restored branch") || git("rev-parse", "topic") != head {
				t.Fatal("branch restore")
			}
			if !strings.HasPrefix(entries[0].restore(ctx).message, "Restore blocked") {
				t.Fatal("existing branch overwritten")
			}
			where := strings.TrimPrefix(entries[1].restore(ctx).message, "Restored files · ")
			if data, e := os.ReadFile(filepath.Join(where, "file")); e != nil || string(data) != "before" {
				t.Fatal(where, e)
			}
			if _, e := os.Stat(filepath.Join(where, ".git")); !os.IsNotExist(e) {
				t.Fatal("restored admin metadata")
			}
		})
	}
}
func TestOpenPRProtection(t *testing.T) {
	calls := 0
	h := strings.Repeat("a", 40)
	do := func(_ context.Context, _ string, v map[string]any, out any) error {
		calls++
		if calls == 1 {
			return json.Unmarshal([]byte(`{"repository":{"open":{"pageInfo":{"hasNextPage":true,"endCursor":"next"},"nodes":[]}}}`), out)
		}
		if v["after"] != "next" {
			t.Fatal(v)
		}
		return json.Unmarshal([]byte(fmt.Sprintf(`{"repository":{"open":{"pageInfo":{"hasNextPage":false},"nodes":[{"number":7,"headRefOid":%q,"headRefName":"feature","baseRefName":"base","headRepository":{"nameWithOwner":"org/app"}}]}}}`, h)), out)
	}
	ctx := context.Background()
	idx := openHeads(ctx, do, "org/app")
	if calls != 2 || !idx.complete {
		t.Fatal(idx)
	}
	for _, name := range []string{"base", "alias", "tracked", "feature"} {
		b := readyBranch(1)
		b.repo = "org/app"
		b.branch = name
		b.head = h
		if name == "base" || name == "tracked" {
			b.head = strings.Repeat("b", 40)
		}
		if name == "tracked" {
			b.upstream = "origin/feature"
		}
		idx.reconcile(ctx, &b)
		if b.eligible() || b.open != 7 {
			t.Fatal(b)
		}
	}
	b := readyBranch(1)
	openIndex{}.reconcile(ctx, &b)
	if b.eligible() {
		t.Fatal("incomplete lookup")
	}
}
func TestRuntimeAndReview(t *testing.T) {
	var c dockerTree
	c.ID = strings.Repeat("1", 64)
	c.State.Running = true
	c.Mounts = append(c.Mounts, struct{ Type, Source string }{"bind", "/work/app/sub"})
	a := activityScan{containers: []dockerTree{c}, paths: []string{"/work/other/file"}}
	ctx := context.Background()
	if a.check(ctx, "/work/ap").activity != "" || a.check(ctx, "/work/app").containers != c.ID || a.check(ctx, "/work/other").activity == "" {
		t.Fatal("path matching")
	}
	b := readyBranch(1)
	b.runtimeInfo = a.check(ctx, "/work/app")
	if b.eligible() {
		t.Fatal("runtime not protected")
	}
	b.committed = time.Now().Add(-40 * 24 * time.Hour).Unix()
	b.headMoved = time.Now().Unix()
	if b.stale(time.Now()) {
		t.Fatal("recent movement")
	}
	m := pullFixture()
	m.trees.active = true
	m.trees.unified = true
	m.Update(tea.WindowSizeMsg{Width: 150, Height: 34})
	d := &dialog{key: "tree-bulk", targets: []worktree{readyBranch(1), readyBranch(2)}, size: "Local branches only"}
	lines, _ := d.bulkLines(90, 24)
	if len(lines) != 5 {
		t.Fatal(lines)
	}
	m.bulkKey(d, "d")
	more, _ := d.bulkLines(90, 24)
	if len(more) <= len(lines) {
		t.Fatal(more)
	}
	m.bulkKey(d, "b")
	if !d.bundle || d.index != 0 {
		t.Fatal("archive toggle")
	}
}

func TestCleanupAliasAndRecoverySearch(t *testing.T) {
	p := pullRequest{Branch: "pr", HeadOID: strings.Repeat("a", 40)}
	rows := "worktree /primary\x00HEAD " + p.HeadOID + "\x00branch refs/heads/main\x00\x00"
	add := func(path, name string) {
		rows += "worktree " + path + "\x00HEAD " + p.HeadOID + "\x00branch refs/heads/" + name + "\x00\x00"
	}
	add("/linked", "sync")
	if path, ok := pullCheckout(rows, p); path != "/linked" || !ok {
		t.Fatal(path)
	}
	add("/also", "another")
	if path, _ := pullCheckout(rows, p); path != "" {
		t.Fatal("ambiguous alias")
	}
	add("/named", "pr")
	if path, _ := pullCheckout(rows, p); path != "/named" {
		t.Fatal(path)
	}
	d := dialog{key: "tree-recovery", allRecords: []recovery{{branch: "Topic", oid: p.HeadOID}, {branch: "second", oid: p.HeadOID}}}
	d.filterRecovery("TOP")
	if len(d.records) != 1 || d.records[0].branch != "Topic" {
		t.Fatal(d.records)
	}
	d.confirm = true
	if _, hint := d.recoveryLines(32, 5); strings.HasPrefix(hint, "y ") {
		t.Fatal("unreadable confirmation")
	}
	d.filterRecovery("")
	if len(d.records) != 2 {
		t.Fatal(d.records)
	}
}
func TestStackHookLifecycle(t *testing.T) {
	dir := t.TempDir()
	hook := filepath.Join(dir, "test hook")
	script := "#!/bin/sh\ncase \"$1\" in\nstatus) if test -e \"$2/active\"; then echo sample; else echo idle; fi;;\nstop) test \"$3\" = sample && mv \"$2/active\" \"$2/stopped\";;\nesac\n"
	if err := os.WriteFile(hook, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORBIT_STACK_HOOK", hook)
	if err := os.WriteFile(filepath.Join(dir, "active"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	a := activityScan{hook: hook}
	v := a.check(ctx, dir)
	if v.activity != "Stack · sample" || v.hook != hook {
		t.Fatal(v)
	}
	if err := os.Rename(filepath.Join(dir, "active"), filepath.Join(dir, "stopped")); err != nil {
		t.Fatal(err)
	}
	if a.check(ctx, dir).activity != "" {
		t.Fatal("idle hook")
	}
}
func TestUnpublishedGuard(t *testing.T) {
	b := readyBranch(1)
	b.head = strings.Repeat("a", 40)
	b.localOnly = true
	b.merged = 0
	b.defaultOID = strings.Repeat("b", 40)
	b.integrated = false
	if !b.unpublishedArchive() || b.eligible() || b.bundleOK() {
		t.Fatal(b)
	}
	for _, mutate := range []func(*worktree){func(v *worktree) { v.open = 9 }, func(v *worktree) { v.protected = true }, func(v *worktree) { v.upstream = "origin/base" }, func(v *worktree) { v.checkedPath = "/linked" }, func(v *worktree) { v.verified = false }} {
		v := b
		mutate(&v)
		if v.unpublishedArchive() {
			t.Fatal(v)
		}
	}
}
