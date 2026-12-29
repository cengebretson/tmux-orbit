package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCleanupHistoryCheckpoints(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	target := worktree{branch: "feature/one", root: "/repo", path: "/repo-one", head: strings.Repeat("a", 40)}
	run := bulkRun{targets: []worktree{target, target}, started: time.Now(), backups: 1, bytes: 1024}
	run.recordStep(target, skippedCleanup("new PR").afterRemoval(), 2049)
	rows, warning := readHistory()
	if warning != "" || len(rows) != 1 || !strings.Contains(rows[0].Summary, "Incomplete") || !strings.Contains(rows[0].Text, "~2.0 MiB freed") || !strings.Contains(rows[0].Text, "1 pending") || !strings.Contains(rows[0].Text, "Partial") {
		t.Fatal(rows, warning)
	}
	run.recordStep(target, failedCleanup("blocked"), 999999)
	rows, warning = readHistory()
	if warning != "" || len(rows) != 1 || strings.Contains(rows[0].Summary, "Incomplete") || !strings.Contains(rows[0].Text, "1 failed") || !strings.Contains(rows[0].Text, "~2.0 MiB freed") {
		t.Fatal(rows, warning)
	}
	dir, err := historyDir()
	if err != nil || !checkPrivate(dir) {
		t.Fatal(dir, err)
	}
	paths, err := os.ReadDir(dir)
	if err != nil || len(paths) != 1 {
		t.Fatal(paths, err)
	}
	if info, err := paths[0].Info(); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("receipt is not private")
	}
	run = bulkRun{targets: []worktree{target}, started: run.started.Add(time.Minute)}
	run.recordStep(target, cleanupOutcome{state: completedAction, treeRemoved: true, branchArchived: true, message: "saved"}, -1)
	rows, _ = readHistory()
	if len(rows) != 2 || len(rows[0].Links) != 1 || !strings.Contains(rows[0].Summary, "unknown") {
		t.Fatal(rows)
	}
	if got := (bulkRun{bytes: 1025}).diskChange(); got != "~2 KiB added" {
		t.Fatal(got)
	}
}

func TestCleanupHistoryNavigation(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	now := time.Now()
	for i := range 52 {
		r := cleanupReceipt{At: now.Add(time.Duration(i) * time.Minute), Summary: "one", Text: "details\n" + strings.Repeat("line\n", 64)}
		if err := r.save(); err != nil {
			t.Fatal(err)
		}
	}
	m := pullFixture()
	m.trees.active, m.trees.unified = true, true
	m.rebuild()
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'L', Text: "L"})
	if cmd == nil {
		t.Fatal("L did not open history")
	}
	m.Update(cmd())
	d := m.overlay
	if d == nil || len(d.history) != 50 || !d.history[0].At.Equal(now.Add(51*time.Minute)) {
		t.Fatal("history order or window")
	}
	if !strings.Contains(ansi.Strip(m.render()), "Cleanup history") {
		t.Fatal("history missing")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if !d.details || d.historyIndex != 1 || d.index == 0 {
		t.Fatal("receipt scroll")
	}
	m.historyKey(d, "R")
	if m.overlay != d || !strings.Contains(d.size, "No backups") {
		t.Fatal("unrelated recovery offered")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.overlay != d || d.details || d.index != 1 {
		t.Fatal("selection lost")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.overlay != nil {
		t.Fatal("history stayed open")
	}
}

func TestCleanupHistoryPrivacyAndErrors(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	r := cleanupReceipt{At: time.Now(), Summary: "bad\x1b[31m", Text: "text\x1b[0m"}
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	dir, _ := historyDir()
	if err := os.WriteFile(filepath.Join(dir, "broken.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("broken.json", filepath.Join(dir, "link.json")); err != nil {
		t.Fatal(err)
	}
	rows, warn := readHistory()
	if len(rows) != 1 || warn == "" || rows[0].Summary != "bad" || rows[0].Text != "text" {
		t.Fatal(warn, rows)
	}
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if r.save() == nil {
		t.Fatal("saved despite unsafe directory")
	}
	if rows, warn := readHistory(); len(rows) > 0 || warn == "" {
		t.Fatal("read despite unsafe directory")
	}
}
