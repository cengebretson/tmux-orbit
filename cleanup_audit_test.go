package main

import (
	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
	"time"
)

func TestCombinedAudit(t *testing.T) {
	m := pullFixture()
	m.static = true
	m.trees.next = time.Now().Add(time.Hour)
	linked := readyBranch(10)
	linked.checkedPath = "/tmp/linked"
	tree := linked
	tree.path = linked.checkedPath
	tree.branchOnly = false
	review := readyBranch(12)
	review.merged = 0
	review.integrated = false
	media := tree
	media.branch = "feature/example"
	media.ignored = "media/\x00private-file"
	media.path = "/tmp/example"
	media.checkedPath = media.path
	media.blocked = "Ignored files"
	m.trees.items = []worktree{tree, media}
	m.trees.branches = []worktree{linked, readyBranch(11), review}
	m.Update(tea.WindowSizeMsg{Width: 166, Height: 34})
	m.Update(tea.KeyPressMsg{Code: tea.KeyF10})
	if !m.trees.unified || len(m.list) != 4 {
		t.Fatal("checkout duplication", len(m.list))
	}
	m.Update(ctrl('a'))
	if len(m.trees.marks) != 2 || m.trees.audit {
		t.Fatal("safe selection")
	}
	m.previewBulk()
	if m.overlay == nil || len(m.overlay.targets) != 2 {
		t.Fatal("combined review")
	}
	lines, _ := m.overlay.bulkLines(90, 28)
	if !strings.Contains(lines[0], "1 delete") {
		t.Fatal(lines)
	}
	esc := tea.KeyPressMsg{Code: tea.KeyEsc}
	m.Update(esc)
	m.Update(esc)
	m.move(2)
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	m.move(3)
	m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	if !m.trees.audit || len(m.trees.marks) != 2 {
		t.Fatal("audit selection")
	}
	m.Update(ctrl('a'))
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	d := m.overlay
	if d == nil || d.key != "tree-audit" || len(d.targets) != 0 || !strings.Contains(d.input, "/tmp/example") || !strings.Contains(d.input, review.branch) || strings.Contains(d.input, "private-file") || strings.Contains(d.input, linked.branch) {
		t.Fatal("prompt scope")
	}
	for _, width := range []int{42, 52, 80, 166} {
		m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
		out := m.render()
		if l.Width(out) != width || l.Height(out) != 30 || !strings.Contains(ansi.Strip(out), "Copy to clipboard") {
			t.Fatal("button geometry", width, l.Width(out), l.Height(out))
		}
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if d.index == 0 {
		t.Fatal("scroll")
	}
	box := d.bounds(m.innerWidth(), m.bodyHeight())
	x := box.x + 4
	if m.framed() {
		x += 3
	}
	_, cmd := m.Update(tea.MouseClickMsg{X: x, Y: m.bodyY() + box.y + box.height - 2, Button: tea.MouseLeft})
	if cmd == nil || m.overlay != nil || m.trees.run != nil {
		t.Fatal("button click")
	}
	// Don't execute cmd against the user's clipboard.
	m.Update(esc)
	m.Update(tea.KeyPressMsg{Code: tea.KeyF10})
	if m.treeView() {
		t.Fatal("return to PRs")
	}
}
