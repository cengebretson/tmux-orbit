package main

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
)

const (
	pullList = iota
	worktreeList
	branchList
	pullViewCount
)

const cleanupList = pullViewCount

func (m *model) toggleCleanup() tea.Cmd {
	if m.treeView() && m.trees.unified {
		return m.selectPullView(m.trees.previousPull)
	}
	return m.selectPullView(cleanupList)
}
func (m *model) pullViewIndex() int {
	if !m.treeView() {
		return pullList
	}
	if m.trees.unified {
		return cleanupList
	}
	if m.trees.branchMode {
		return branchList
	}
	return worktreeList
}

func (m *model) cyclePullView(delta int) tea.Cmd {
	if m.pullViewIndex() == cleanupList {
		return m.selectPullView(pullList)
	}
	return m.selectPullView((m.pullViewIndex() + delta + pullViewCount) % pullViewCount)
}

func (m *model) selectPullView(next int) tea.Cmd {
	prev := m.pullViewIndex()
	if prev == next {
		return nil
	}
	m.restorePanel()
	m.trees.reveal = ""
	m.trees.marks = nil
	m.trees.audit = false
	m.trees.unified = next == cleanupList
	if m.trees.unified {
		m.trees.previousPull = prev
	}
	m.trees.active = next != pullList
	m.trees.branchMode = next == branchList
	m.rebuild()
	cmd := m.resetPreview()
	if m.static || m.plain {
		return cmd
	}
	m.glide = &selectionGlide{start: time.Now(), from: float64(prev), position: float64(prev), to: next}
	return tea.Batch(cmd, m.glide.next())
}

// Crossfade only the endpoints, including when F4 wraps from Branches to PRs.
func (m *model) pullTab(i int, label string) string {
	active := i == m.pullViewIndex()
	strength := 0.0
	if active {
		strength = 1
	}
	if a := m.glide; a != nil {
		progress := (a.position - a.from) / (float64(a.to) - a.from)
		if active {
			strength = progress
		} else if i == int(a.from) {
			strength = 1 - progress
		}
	}
	if strength == 0 && !active {
		return paint(" "+label+" ", muted, mantle, false)
	}
	fg := widgetBlend(muted, accents[pulls], strength)
	bg := widgetBlend(mantle, "#203e43", strength)
	return m.pill(label, fg, bg, mantle)
}

func (m *model) pullNavigation(w int) (string, []tabHit) {
	names := [pullViewCount]string{"PRs", "Worktrees", "Branches"}
	icons := [pullViewCount]string{"󰈈", "󰉋", ""}
	counts := [pullViewCount]int{len(m.pr.items), len(m.trees.items), len(m.trees.branches)}
	hint := paint("   F4 cycle", muted, mantle, false)
	// Drop icons, then counts, to keep all three names visible at 32 columns.
	for detail := 3; ; detail-- {
		var row string
		var hits []tabHit
		for i, label := range names {
			if detail >= 2 {
				if i != pullList && m.trees.next.IsZero() && counts[i] == 0 {
					label += " –"
				} else {
					label += fmt.Sprintf(" %d", counts[i])
				}
			}
			if detail == 3 {
				label = m.icon(icons[i]) + label
			}
			if i > 0 {
				row += paint(" ", muted, mantle, false)
			}
			start := l.Width(row)
			row += m.pullTab(i, label)
			hits = append(hits, tabHit{i, start, l.Width(row)})
		}
		if w >= 48 {
			if detail > 1 && l.Width(row)+18 > w {
				continue
			}
			if l.Width(row)+l.Width(hint)+14 > w {
				hint = paint(" F4 ", muted, mantle, false)
			}
			row += hint + paint(" ", muted, mantle, false)
			start := l.Width(row)
			row += m.pullTab(cleanupList, "F10 Cleanup")
			hits = append(hits, tabHit{cleanupList, start, l.Width(row)})
			return fill(row, w, mantle), hits
		} else if m.pullViewIndex() == cleanupList {
			return fill(m.pullTab(cleanupList, "Cleanup")+paint(" F10 Back", muted, mantle, false), w, mantle), []tabHit{{cleanupList, 0, w}}
		}
		if detail > 1 && l.Width(row)+4 > w {
			continue
		}
		if l.Width(row)+l.Width(hint)+1 > w {
			hint = paint(" F4 ", muted, mantle, false)
		}
		return fill(row+hint, w, mantle), hits
	}
}
