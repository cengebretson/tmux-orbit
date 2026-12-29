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
		if branch && !strings.Contains(ansi.Strip(lines[0]), "Delete") {
			t.Fatal("branch action missing")
		}
		if !strings.Contains(ansi.Strip(lines[0]), "[x] Fix login") || strings.Contains(ansi.Strip(lines[1]), item.branch) || !strings.Contains(ansi.Strip(lines[1]), issuePattern.FindString(item.branch)) || !strings.Contains(ansi.Strip(strings.Join(lines, " ")), "Merged #13") {
			t.Fatal(lines)
		}
	}
}

func TestPullLabelConsistency(t *testing.T) {
	m := pullFixture()
	r := m.selected()
	p := r.pr
	p.Labels = []string{"frontend"}
	for _, hex := range []string{"c8efda", "000000", "invalid", ""} {
		p.LabelColors = map[string]string{"frontend": hex}
		fg, bg := p.labelTone("frontend")
		if hex == "c8efda" && fg != "#c8efda" || hex == "000000" && fg == "#000000" || len(hex) != 6 && fg != green {
			t.Fatalf("tone for %q: %s", hex, fg)
		}
		chip := paint("frontend", fg, bg, true)
		list := m.pullListEntry(r, 90, true, m.pullColumns(90))[1]
		preview := strings.Join(m.pullDetails(r, 60, 12), "\n")
		if !strings.Contains(list, chip) || !strings.Contains(preview, chip) {
			t.Fatal("label colors differ", hex)
		}
	}
}

func TestPullSplitGeometry(t *testing.T) {
	m := pullFixture()
	for _, height := range []int{16, 22, 25, 26, 34} {
		m.Update(tea.WindowSizeMsg{Width: 166, Height: height})
		lines := strings.Split(ansi.Strip(m.render()), "\n")
		if len(lines) != height || !strings.Contains(lines[m.standardBodyY()], "╭─") {
			t.Fatal("preview misaligned", height)
		}
		for _, line := range lines {
			if l.Width(line) != m.w {
				t.Fatalf("width %d: %q", l.Width(line), line)
			}
		}
		nav := lines[m.pullNavY()]
		if strings.Contains(nav, "F4") || strings.Contains(nav, "F10") || !strings.Contains(nav, "Cleanup") {
			t.Fatal(nav)
		}
	}
	slots := m.slots()
	if len(slots) != 3 || !slots[1].gap || !slots[2].gap || slots[1].y != slots[0].y+slots[0].height+2 {
		t.Fatal(slots)
	}
	if m.hitRow(slots[1].y-2) != -1 {
		t.Fatal("spacer clickable")
	}
	m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 8, Y: m.bodyY() + slots[1].y - 1})
	if !m.pr.folded[2] {
		t.Fatal("missed heading")
	}
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown, X: m.w - 10, Y: m.pullNavY()})
	if m.treeView() {
		t.Fatal("preview wheel switched tabs")
	}
	m.Update(ctrl('l'))
	for _, s := range m.slots() {
		if s.gap {
			t.Fatal("compact spacing")
		}
	}
}
