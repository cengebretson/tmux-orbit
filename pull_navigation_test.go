package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestPullNavigationLayout(t *testing.T) {
	for _, size := range [][2]int{{32, 8}, {60, 16}, {60, 21}, {60, 22}, {80, 22}, {110, 25}, {160, 34}} {
		m := pullFixture()
		m.softCaps, m.static, m.plain = true, true, false
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		w := m.pullNavWidth()
		nav, hits := m.pullNavigation(w)
		lines := strings.Split(m.render(), "\n")
		gap := 0
		if m.h >= 22 {
			gap = 1
		}
		y := m.searchY() + 1 + gap
		if gap > 0 && m.panelLift() == 0 && lines[y-1] != lines[y+1] {
			t.Fatalf("%v uneven navigation spacing", size)
		}
		if len(lines) != m.h || l.Width(nav) != w || m.bodyY() != y+1+gap || !strings.Contains(ansi.Strip(lines[y]), ansi.Strip(nav)) || strings.Contains(ansi.Strip(lines[y-1]), "F4") {
			t.Fatalf("%v layout %q", size, ansi.Strip(m.render()))
		}
		for _, s := range []string{"PRs", "Worktrees", "Branches"} {
			if !strings.Contains(ansi.Strip(nav), s) {
				t.Fatalf("%v missing %s", size, s)
			}
		}
		if !strings.Contains(nav, softLeft) || !strings.Contains(nav, softRight) {
			t.Fatal("missing soft caps")
		}
		x := hits[branchList].start
		if m.framed() {
			x += 3
		}
		m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		if m.pullViewIndex() != branchList || m.glide != nil {
			t.Fatalf("%v click", size)
		}
		m.Update(tea.MouseWheelMsg{X: x, Y: y, Button: tea.MouseWheelUp})
		if m.pullViewIndex() != worktreeList {
			t.Fatal("wheel")
		}
	}
}

func TestPullNavigationFade(t *testing.T) {
	m := pullFixture()
	m.static, m.plain = false, false
	m.selectPullView(branchList)
	stale := m.glide
	m.Update(tea.KeyPressMsg{Code: tea.KeyF4})
	a := m.glide
	if a == nil || m.pullViewIndex() != pullList {
		t.Fatal("wrap")
	}
	m.Update(glideStep{stale, time.Now().Add(time.Second)})
	m.Update(glideStep{a, a.start.Add(glideDuration / 2)})
	if a.position != 1 || m.pullTab(worktreeList, "W") != paint(" W ", muted, mantle, false) {
		t.Fatal("unexpected intermediate selection")
	}
	m.Update(glideStep{a, a.start.Add(glideDuration)})
	if m.glide != nil {
		t.Fatal("fade didn't finish")
	}
	m.plain = true
	m.cyclePullView(1)
	if m.glide != nil {
		t.Fatal("plain mode animation")
	}
}

func TestSelectedFoldedGroups(t *testing.T) {
	for _, mode := range []string{"PRs", "Worktrees", "Branches", "Cleanup"} {
		t.Run(mode, func(t *testing.T) {
			m := pullFixture()
			m.trees.active = mode != "PRs"
			m.trees.branchMode = mode == "Branches"
			m.trees.unified = mode == "Cleanup"
			m.list = []row{{section: 0, count: 7, folded: true}, {section: 1, count: 3, folded: true}}
			m.cur().index = 0
			m.softCaps = true
			for _, plain := range []bool{false, true} {
				m.plain = plain
				for _, w := range []int{24, 48, 96} {
					c := m.pullColumns(w)
					line := ansi.Strip(m.pullHeading(0, w, c))
					if l.Width(line) != w || strings.Count(line, m.disclosure(true)) != 1 || !strings.Contains(line, "  7") {
						t.Fatal(w, line)
					}
					if strings.HasPrefix(line, softLeft) == plain || strings.Contains(line, "Enter to expand") != (w >= 48) {
						t.Fatal(w, line)
					}
					if strings.Contains(m.pullHeading(1, w, c), "to expand") {
						t.Fatal("inactive group shows a key hint")
					}
				}
			}
			if m.treeView() {
				m.trees.marks = map[string]worktree{}
				if !strings.Contains(m.pullHeading(0, 96, m.pullColumns(96)), "Right to expand") {
					t.Fatal("Enter is reserved for bulk review")
				}
			}
		})
	}
}
