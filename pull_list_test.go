package main

import (
	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestTwoLinePullEntry(t *testing.T) {
	m := pullFixture()
	r := m.selected()
	p := r.pr
	p.Title = "APP-22: Fix retries"
	p.Jira.Key = "APP-22"
	p.Labels = []string{"frontend", "Ready For Review", "文書"}
	p.IdleDays = 3
	for _, plain := range []bool{false, true} {
		m.plain = plain
		for _, w := range []int{32, 48, 108} {
			lines := m.pullListEntry(r, w, true, m.pullColumns(w))
			if len(lines) != 2 || l.Width(lines[0]) != w || l.Width(lines[1]) != w {
				t.Fatal(w, lines)
			}
			title, meta := ansi.Strip(lines[0]), ansi.Strip(lines[1])
			if !strings.Contains(title, "Fix retries") || !strings.Contains(title, "2 threads") || strings.Contains(title, "APP-22") || !strings.Contains(meta, "#42 · APP-22") {
				t.Fatal(title, meta)
			}
			if w == 108 && (!strings.Contains(meta, "Ready For Review") || !strings.Contains(meta, "文書")) || w == 32 && !strings.Contains(meta, "+3") {
				t.Fatal(w, meta)
			}
		}
	}
}
func TestPullFoldAndScroll(t *testing.T) {
	m := pullFixture()
	m.Update(tea.WindowSizeMsg{Width: 102, Height: 16})
	last := len(m.list) - 1
	m.move(last)
	if !m.list[last].folded || m.listLayout().span(last) != 1 {
		t.Fatal("drafts should start folded")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if p := m.selected().pr; p == nil || !p.IsDraft {
		t.Fatal("draft did not expand")
	}
	for i := range m.list {
		m.move(i)
		found := false
		for _, s := range m.slots() {
			if s.index == i {
				found = true
				if s.height != 2 || m.hitRow(s.y) != i || m.hitRow(s.y+1) != i {
					t.Fatal(s)
				}
			}
		}
		if !found {
			t.Fatal("selection scrolled off screen", i)
		}
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	m.Update(tea.PasteMsg{Content: "#draft"})
	if len(m.list) != 1 || m.selected().pr == nil {
		t.Fatal("filter must reveal folded matches")
	}
	m.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	if m.rowHeight() != 1 {
		t.Fatal("compact toggle")
	}
}

func TestTwoLineCleanup(t *testing.T) {
	m := pullFixture()
	m.trees.active = true
	for _, branch := range []bool{false, true} {
		item := readyBranch(12)
		item.branchOnly = branch
		item.path = "/tmp/example"
		m.trees.branchMode = branch
		m.trees.items = []worktree{item}
		m.trees.branches = []worktree{item}
		m.trees.marks = map[string]worktree{}
		m.rebuild()
		m.markTrees(false)
		lines := m.pullListEntry(m.selected(), 80, true, pullColumns{shared: item.repo})
		if !strings.Contains(ansi.Strip(lines[0]), "[x] Fix login") || !strings.Contains(ansi.Strip(lines[1]), item.branch) || !strings.Contains(ansi.Strip(lines[0]), "Merged #13") {
			t.Fatal(lines)
		}
	}
}
