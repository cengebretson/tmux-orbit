package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type treeSize struct {
	path, size string
	ignored    map[string]string
}
type bulkPrepared struct {
	d    *dialog
	size string
}

func diskKiB(ctx context.Context, path string) int64 {
	if !filepath.IsAbs(path) {
		return -1
	}
	out, err := exec.CommandContext(ctx, "du", "-sk", path).Output()
	var n int64
	if err != nil {
		return -1
	}
	if _, err = fmt.Sscan(string(out), &n); err != nil {
		return -1
	}
	return n
}

func diskLabel(k int64) string {
	if k < 0 {
		return "Unknown"
	}
	if k >= 1024*1024 {
		return fmt.Sprintf("%.1f GiB", float64(k)/(1024*1024))
	}
	if k >= 1024 {
		return fmt.Sprintf("%.1f MiB", float64(k)/1024)
	}
	return fmt.Sprintf("%d KiB", k)
}

func (m *model) treeSizeCmd() tea.Cmd {
	r := m.selected()
	if !m.preview || r.tree == nil || r.tree.branchOnly || m.trees.loading || m.trees.measuring != "" || m.trees.sizes[r.tree.path] != "" {
		return nil
	}
	t := *r.tree
	m.trees.measuring = t.path
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		v := treeSize{path: t.path, size: diskLabel(diskKiB(ctx, t.path)), ignored: map[string]string{}}
		if t.ignored != "" {
			for i, name := range strings.Split(t.ignored, "\x00") {
				if i >= 20 || ctx.Err() != nil {
					break
				}
				if filepath.IsLocal(name) {
					v.ignored[name] = diskLabel(diskKiB(ctx, filepath.Join(t.path, name)))
				}
			}
		}
		return v
	}
}

func (m *model) markTrees(all bool) {
	if all {
		clear(m.trees.marks)
	}
	for i, r := range m.list {
		if !all && i != m.cur().index {
			continue
		}
		if r.folded || r.tree == nil || r.section != readyGroup {
			if !all {
				m.notice = "Only ready items can be selected"
			}
			continue
		}
		if _, ok := m.trees.marks[r.key]; ok {
			delete(m.trees.marks, r.key)
		} else {
			m.trees.marks[r.key] = *r.tree
		}
	}
}

func (m *model) previewBulk() tea.Cmd {
	if m.trees.loading || m.busy || m.err != nil {
		return nil
	}
	if len(m.trees.marks) == 0 {
		m.notice = "Select ready items first"
		return nil
	}
	d := &dialog{key: "tree-bulk", target: m.selected()}
	for _, r := range m.list {
		if saved, ok := m.trees.marks[r.key]; ok && r.tree != nil && r.section == readyGroup && saved == *r.tree {
			d.targets = append(d.targets, saved)
		}
	}
	if len(d.targets) != len(m.trees.marks) {
		m.notice = "Selection changed · Ctrl-A to select visible ready items again"
		return nil
	}
	m.overlay = d
	if m.trees.branchMode {
		d.size = "Local branches only"
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		sizes := make([]int64, len(d.targets))
		parallel(len(sizes), func(i int) { sizes[i] = diskKiB(ctx, d.targets[i].path) })
		var total int64
		for _, n := range sizes {
			if n < 0 {
				return bulkPrepared{d, "Disk estimate unavailable"}
			}
			total += n
		}
		return bulkPrepared{d, "Estimated disk use  " + diskLabel(total)}
	}
}

func (d *dialog) bulkLines(w, h int) ([]string, int) {
	var rows []string
	for i, t := range d.targets {
		path := first(t.path, t.root)
		label := fmt.Sprintf("%d  #%d  %.12s  %s  %s", i+1, t.merged, t.head, t.branch, path)
		rows = append(rows, strings.Split(ansi.Hardwrap(safe(label), max(1, w-4), true), "\n")...)
	}
	page := max(1, h-5)
	end := max(0, len(rows)-page)
	start := min(d.index, end)
	what := "worktrees · keep branches"
	if d.targets[0].branchOnly {
		what = "local branches"
	}
	lines := []string{fmt.Sprintf("Remove %d %s?", len(d.targets), what), first(d.size, "Estimating disk use…")}
	lines = append(lines, rows[start:min(start+page, len(rows))]...)
	hint := "PgDn to review all · Esc cancel"
	if start == end && d.size != "" {
		hint = "y Confirm all · Esc cancel"
	}
	return append(lines, hint), end
}

func (m *model) bulkKey(d *dialog, k string) tea.Cmd {
	if k == "n" {
		m.overlay = nil
		return nil
	}
	w, h := min(96, m.innerWidth()-2), m.bodyHeight()
	_, end := d.bulkLines(w, h)
	switch k {
	case "pgdown", "down":
		d.index = min(end, d.index+max(1, h-5))
	case "pgup", "up":
		d.index = max(0, d.index-max(1, h-5))
	case "y":
		if w < 44 || h < 6 || d.index < end || d.size == "" || m.err != nil || m.trees.loading {
			return nil
		}
		m.overlay = nil
		m.busy = true
		m.epoch++
		run := bulkRun{targets: d.targets}
		m.trees.progress = run.progress()
		return run.step()
	}
	return nil
}

// Return to the event loop between targets. Never queue multiple removals.
type bulkRun struct {
	targets       []worktree
	next, removed int
	do            graphQuery
}

func (b bulkRun) progress() string {
	return fmt.Sprintf("Checking %d/%d · %d removed · %d skipped", b.next+1, len(b.targets), b.removed, b.next-b.removed)
}
func (b bulkRun) step() tea.Cmd {
	return func() tea.Msg {
		if b.next == 0 && b.do == nil {
			b.do = treeClient()
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		outcome := cleanTree(ctx, b.targets[b.next], false, b.do, treeInUse)
		if strings.HasPrefix(string(outcome), "Removed ") {
			b.removed++
		}
		b.next++
		return b
	}
}
