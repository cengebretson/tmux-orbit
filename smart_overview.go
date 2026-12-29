package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type cleanupCounts struct {
	trees, branches int
	paths           string
}
type overviewSize struct {
	paths, label string
	sizes        map[string]string
	kib          map[string]int64
}

func (m *model) measureOverview() tea.Cmd {
	if m.trees.loading || m.trees.overviewSizePending != "" {
		return nil
	}
	rows := m.list
	if m.treeView() {
		rows = []row{{cleanup: &cleanupCounts{paths: m.trees.summary.paths}}}
	} else if m.tab != overview {
		return nil
	}
	for _, r := range rows {
		if r.cleanup == nil || r.cleanup.paths == "" || r.cleanup.paths == m.trees.overviewSize.paths {
			continue
		}
		paths := r.cleanup.paths
		m.trees.overviewSizePending = paths
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			names := strings.Split(paths, "\x00")
			sizes := make([]int64, len(names))
			parallel(len(names), func(i int) { sizes[i] = diskKiB(ctx, names[i]) })
			result := overviewSize{paths: paths, sizes: map[string]string{}, kib: map[string]int64{}}
			var sum int64
			for i, size := range sizes {
				if size >= 0 {
					result.sizes[names[i]] = diskLabel(size)
					result.kib[names[i]] = size
					sum += size
				}
			}
			if len(result.sizes) == len(names) {
				result.label = diskLabel(sum)
			}
			return result
		}
	}
	return nil
}

func (r row) overviewItem() bool { return r.cleanup != nil || r.pr != nil && r.tree == nil }

func (p pullRequest) overviewGroup() overviewSection {
	switch p.group() {
	case 0, 4:
		return attention
	case 2:
		if !p.Incomplete && !p.Checks.Partial && p.Checks.Passed > 0 && p.Checks.Pending == 0 && p.MergeStateStatus == "CLEAN" {
			return completed
		}
	}
	return sectionCount
}

// Combine matching signals only within the same section. A running
// agent and a failing PR still need separate destinations.
func (m *model) addOverviewItems(q string) {
	if m.pr.provider == "" {
		return
	}
	if m.pr.warning == "" {
		for _, r := range m.pullRows(q) {
			r.section = r.pr.overviewGroup()
			if r.section == sectionCount && q == "" && r.pr.Change != "" {
				stamp, _, _ := strings.Cut(m.visit, ":")
				if since := num(stamp); since > 0 && r.pr.ChangedAt > since {
					r.section = away
				}
			}
			if r.section == sectionCount || (r.section == completed && m.pr.loading && m.now.Sub(m.pr.stamp) > m.pr.interval) {
				continue
			}
			linked := slices.IndexFunc(m.list, func(agent row) bool {
				return agent.kind == leaf && agent.section == r.section && agent.id != "" && agent.id == r.id && m.checkoutPull(m.pr.paths[agent.directory()]) == r.pr
			})
			if linked >= 0 && r.section != away {
				label, _ := r.pr.status()
				m.list[linked].summary = fmt.Sprintf("PR #%d · %s", r.pr.Number, label)
				continue
			}
			m.list = append(m.list, r)
		}
	}
	if q == "" && !m.trees.loading && m.trees.warning == "" && m.pr.warning == "" {
		var paths []string
		count := func(items []worktree) int {
			n := 0
			for i := range items {
				if items[i].eligible() && m.assessedRow(&items[i]).section == readyGroup {
					if !items[i].branchOnly {
						paths = append(paths, items[i].path)
					}
					n++
				}
			}
			return n
		}
		c := cleanupCounts{trees: count(m.trees.items), branches: count(m.trees.branches)}
		c.paths = strings.Join(paths, "\x00")
		if c.trees+c.branches > 0 {
			m.list = append(m.list, row{kind: leaf, key: "overview:cleanup", section: housekeeping, cleanup: &c})
		}
	}
	slices.SortStableFunc(m.list, func(a, b row) int { return int(a.section - b.section) })
}

func (m *model) overviewItemLine(r row, w int, on bool, bg string) string {
	var name, title, status, age string
	tone := accents[pulls]
	if c := r.cleanup; c != nil {
		name = m.icon("󰉋") + "Cleanup"
		title = quantity(c.trees, "worktree") + " · " + c.branchLabel()
		status = "Review"
		if size := m.trees.overviewSize; size.paths == c.paths && size.label != "" {
			status = size.label
		}
		if w < 48 {
			name = ""
			title = fmt.Sprintf("%d trees · %s", c.trees, c.branchLabel())
		}
	} else {
		name = fmt.Sprintf("%sPR #%d", m.icon("󰈈"), r.pr.Number)
		title = safe(r.pr.Title)
		status, tone = r.pr.status()
		age = m.pullAge(r.pr)
		if r.section == completed && !r.pr.readyForMerge() {
			status = "Approved"
		}
		if r.pr.ForReview {
			status = "Your review"
			tone = sapphire
		}
		if r.pr.Change != "" {
			title = safe(r.pr.Change) + " · " + title
		}
	}
	right := paint(" "+status+" ", tone, bg, true)
	if w >= 50 {
		right += paint(fmt.Sprintf("%4s ", age), muted, bg, false)
	}
	left := paint(" "+name+"  ", accents[pulls], bg, on)
	left += paint(ansi.Truncate(title, max(0, w-2-l.Width(left+right)), "…"), text, bg, on)
	return m.roundedRow(pair(left, right, w-2, bg), bg, mantle)
}

func (c cleanupCounts) branchLabel() string {
	if c.branches == 1 {
		return "1 branch"
	}
	return fmt.Sprintf("%d branches", c.branches)
}

func (c cleanupCounts) details(w, h int) []string {
	var lines []string
	for _, s := range []string{"Ready to review", quantity(c.trees, "worktree"), c.branchLabel(), "", "Enter opens the #safe list. Use Ctrl-K to choose a list. Removal requires review and confirmation."} {
		for _, line := range strings.Split(ansi.Wrap(s, max(1, w-4), ""), "\n") {
			lines = append(lines, fill(paint("  "+line, text, mantle, false), w, mantle))
		}
	}
	for len(lines) < h {
		lines = append(lines, fill("", w, mantle))
	}
	return lines
}

func (m *model) openCandidates(branches bool) tea.Cmd {
	m.trees.unified = false
	m.trees.marks = nil
	m.trees.active, m.trees.branchMode = true, branches
	m.changeView(pulls)
	m.cur().input.SetValue("#safe")
	return m.filterSearch()
}

func (m *model) overviewChoices(r row) []choice {
	if c := r.cleanup; c != nil {
		var opts []choice
		if c.trees > 0 {
			opts = append(opts, choice{"review-trees", "Review eligible worktrees"})
		}
		if c.branches > 0 {
			opts = append(opts, choice{"review-branches", "Review eligible branches"})
		}
		return opts
	}
	return slices.DeleteFunc(m.pullChoices(), func(c choice) bool {
		return c.key == "enter" || c.key == "pr-report" || c.key == "pr-refresh" && m.pr.provider != "github"
	})
}
