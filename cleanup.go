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
		if m.trees.unified && m.trees.audit && len(m.trees.marks) > 0 {
			m.notice = "Esc clears audit selection before selecting safe items"
			return
		}
		clear(m.trees.marks)
		m.trees.audit = false
	}
	for i, r := range m.list {
		if !all && i != m.cur().index {
			continue
		}
		if all && r.tree != nil && r.tree.retainLocal() {
			m.notice = "Local commits · use Space to select individually"
			continue
		}
		if !m.markable(r) || all && r.section != readyGroup {
			if !all {
				m.notice = "Only ready items can be selected"
			}
			continue
		}
		audit := r.section == reviewGroup
		if len(m.trees.marks) > 0 && audit != m.trees.audit {
			m.notice = "Esc clears selection · audit and cleanup are separate"
			return
		}
		m.trees.audit = audit
		if _, ok := m.trees.marks[r.key]; ok {
			delete(m.trees.marks, r.key)
		} else {
			m.trees.marks[r.key] = *r.tree
		}
	}
}

func (m *model) previewBulk() tea.Cmd {
	if m.trees.run != nil || m.trees.loading || m.busy || m.err != nil {
		return nil
	}
	if m.trees.unified && m.trees.audit && len(m.trees.marks) > 0 {
		return m.auditPreview()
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
	var paths []string
	for _, t := range d.targets {
		if !t.branchOnly {
			paths = append(paths, t.path)
		}
	}
	if len(paths) == 0 {
		d.size = "Local branches only"
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		sizes := make([]int64, len(paths))
		parallel(len(sizes), func(i int) { sizes[i] = diskKiB(ctx, paths[i]) })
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

func (d *dialog) canBundle() bool {
	for _, t := range d.targets {
		if !t.bundleOK() {
			return false
		}
	}
	return len(d.targets) > 0
}
func (d *dialog) bulkLines(w, h int) ([]string, int) {
	var rows []string
	var owners []int
	archives, branches := 0, 0
	for i, t := range d.targets {
		add := func(label string) {
			for _, line := range strings.Split(ansi.Hardwrap(safe(label), max(1, w-4), true), "\n") {
				owners = append(owners, i+1)
				rows = append(rows, line)
			}
		}
		operation := "Remove   "
		if t.branchOnly {
			branches++
			operation = "Delete   "
			if t.archiveOnly() || d.bundle {
				archives++
				operation = "Archive  "
			}
		}
		if d.bundle && !t.branchOnly {
			operation = "Remove + archive  "
		}
		label := t.branch
		if len(d.targets) > 1 && d.targets[0].root != t.root {
			label = t.root + " / " + label
		}
		add(fmt.Sprintf("%02d  %s%s", i+1, operation, label))
		if d.details {
			add(fmt.Sprintf("    %s   ·   %.12s", t.evidence(), t.head))
			add("    " + first(t.path, t.root))
		}
		if (t.archiveOnly() || d.bundle) && d.details {
			add("    Recover from " + t.archiveRef())
		}
		if t.checkoutOnly() {
			if t.retainLocal() {
				add("    Keep local commits on " + t.branch)
			}
			if t.plan.copies != "" {
				add("    Remove duplicate " + strings.ReplaceAll(t.plan.copies, "\x00", ", "))
				if d.details {
					add("    Original stays in " + t.root)
				}
			}
			if t.plan.generated != "" {
				add("    Discard generated " + strings.ReplaceAll(t.plan.generated, "\x00", ", "))
			}
		}
		if d.details && i < len(d.targets)-1 {
			add("")
		}
	}
	page := max(1, h-5)
	end := max(0, len(rows)-page)
	start := min(d.index, end)
	last := min(start+page, len(rows))
	title := fmt.Sprintf("Branches · archive %d · delete %d", archives, branches-archives)
	if branches == 0 {
		title = fmt.Sprintf("Remove %d · keep branches", len(d.targets))
	}
	if branches > 0 && branches < len(d.targets) {
		title = fmt.Sprintf("%d keep branch · %d archive · %d delete", len(d.targets)-branches, archives, branches-archives)
	}
	if d.bundle {
		title = fmt.Sprintf("Back up + remove %d · archive %d", len(d.targets)-branches, len(d.targets))
		if branches == len(d.targets) {
			title = fmt.Sprintf("Archive %d branches · keep commits", branches)
		}
	}
	size := strings.Replace(first(d.size, "Measuring…"), "Estimated disk use  ", "≈ ", 1)
	summary := fmt.Sprintf("%d–%d of %d    %s", owners[start], owners[last-1], len(d.targets), size)
	if d.bundle && branches < len(d.targets) {
		summary = fmt.Sprintf("%d–%d/%d · ZIP includes ignored files + secrets", owners[start], owners[last-1], len(d.targets))
	}
	lines := []string{title, summary}
	lines = append(lines, rows[start:last]...)
	hint := "PgDn review more · Esc cancel"
	if start == end {
		hint = "Measuring disk use… · Esc cancel"
		if d.size != "" {
			hint = "y Confirm all · Esc cancel"
		}
	}
	if d.canBundle() {
		action := "B Backup + archive"
		if branches == len(d.targets) {
			action = "B Archive all"
		}
		if d.bundle {
			action = "B Standard"
		}
		if len(hint)+len(action)+8 <= w {
			hint = action + "   " + hint
		}
	}
	if len(hint)+15 <= w {
		if d.details {
			hint = "D Compact   " + hint
		} else {
			hint = "D Details   " + hint
		}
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
	case "d", "D":
		d.details = !d.details
		d.index = 0
	case "b", "B":
		if d.canBundle() {
			d.bundle = !d.bundle
			d.index = 0
		}
	case "down":
		d.index = min(end, d.index+1)
	case "up":
		d.index = max(0, d.index-1)
	case "pgdown":
		d.index = min(end, d.index+max(1, h-5))
	case "pgup":
		d.index = max(0, d.index-max(1, h-5))
	case "y":
		if d.bundle && (!d.canBundle() || w < 54) {
			return nil
		}
		if w < 44 || h < 6 || (len(d.targets) > 1 && w < 54 && m.trees.unified) || d.index < end || d.size == "" || m.err != nil || m.trees.loading {
			return nil
		}
		return m.startCleanup(bulkRun{targets: d.targets, bundle: d.bundle})
	}
	return nil
}

// Return to the event loop between targets. Never queue multiple removals.
type bulkRun struct {
	protectedPRs                     int
	bundle                           bool
	extra                            string
	restore                          recovery
	receipt                          string
	bytes                            int64
	treesDone, branchesDone, backups int
	targets                          []worktree
	next, removed, failed, archived  int
	do                               graphQuery
	deleteBranch                     bool
	outcome                          result
}

func (m *model) startCleanup(run bulkRun) tea.Cmd {
	if m.trees.run != nil || m.trees.loading || m.busy || len(run.targets) == 0 {
		return nil
	}
	m.overlay = nil
	m.trees.marks = nil
	ids := map[string]bool{}
	for _, t := range m.trees.branches {
		if t.open > 0 && t.prMatch != "Multiple PRs" {
			ids[fmt.Sprintf("%s#%d", t.repo, t.open)] = true
		}
	}
	run.protectedPRs = len(ids)
	m.trees.run = &run
	return run.step()
}

func (m *model) quitWhenIdle() tea.Cmd {
	if m.dashboard != nil && (m.jump != "" || m.returning) {
		target, back := m.jump, m.returning
		m.jump, m.returning = "", false
		if m.jumping {
			return nil
		}
		m.jumping = true
		return dashboardJump(*m.dashboard, target, back)
	}
	if m.trees.run == nil {
		return tea.Quit
	}
	m.jump = ""
	m.returning = false
	return nil
}

func (b bulkRun) footer(w int, stopping bool) string {
	status := fmt.Sprintf(" Cleanup %d/%d ", b.next+1, len(b.targets))
	hint := " · Ctrl-C stop after current"
	if stopping {
		hint = " · Stopping after current"
	}
	if w < 56 {
		hint = " · ^C stop"
		if stopping {
			hint = " · Stopping"
		}
	}
	line := paint(status, sapphire, mantle, true)
	if w >= 70 {
		n := min(16, w-58)
		done := b.next * n / len(b.targets)
		line += paint(strings.Repeat("━", done), green, mantle, false) + paint(strings.Repeat("─", n-done), edge, mantle, false)
	}
	counts := fmt.Sprintf("  %d removed · %d skipped · %d failed", b.removed, b.next-b.removed-b.failed, b.failed)
	if ansi.StringWidth(line+counts+hint) <= w {
		line += paint(counts, text, mantle, false)
	}
	line += paint(hint, peach, mantle, false)
	if room := w - ansi.StringWidth(line) - 3; room > 6 {
		line += paint("   "+ansi.Truncate(safe(b.targets[b.next].branch), room, "…"), muted, mantle, false)
	}
	return line
}
func (b bulkRun) step() tea.Cmd {
	return func() tea.Msg {
		if b.next == 0 && b.do == nil && (b.extra == "" || b.extra == "tree-local-archive") {
			b.do = treeClient()
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		t := b.targets[b.next]
		outcome := b.execute(ctx, t, treeInUse)
		b.receipt += fmt.Sprintf("%s  ·  %s\n%s\n\n", first(t.branch, t.path), first(t.path, t.root), outcome)
		if strings.HasPrefix(string(outcome), "Removed worktree") || strings.HasPrefix(string(outcome), "Worktree removed") {
			b.treesDone++
		}
		if outcome == "Removed local branch" || outcome == "Removed worktree and local branch" {
			b.branchesDone++
		}
		b.outcome = outcome
		if strings.HasPrefix(string(outcome), "Archived ") || strings.Contains(string(outcome), "· archived branch") {
			b.archived++
			b.removed++
		} else if strings.HasPrefix(string(outcome), "Removed ") || strings.HasPrefix(string(outcome), "Restored ") || strings.HasPrefix(string(outcome), "Stopped ") || strings.HasPrefix(string(outcome), "Saved ") {
			b.removed++
		} else if strings.HasPrefix(string(outcome), "Git ") || strings.HasPrefix(string(outcome), "Worktree removed") {
			b.failed++
		}
		b.next++
		return b
	}
}
