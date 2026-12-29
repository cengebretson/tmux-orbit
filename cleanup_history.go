package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Receipt keys can narrow a live recovery listing, never supply a restore target.
type historyLink struct{ Root, Branch, OID, File string }

func recoveryKeyFor(v recovery) historyLink { return historyLink{v.root, v.branch, v.oid, v.file} }

type cleanupReceipt struct {
	At            time.Time
	Summary, Text string
	Links         []historyLink
}

type historyResult struct {
	dialog   *dialog
	receipts []cleanupReceipt
	warning  string
}

func historyDir() (string, error) {
	root := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(root) {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) {
			return "", os.ErrInvalid
		}
		root = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(root, "tmux-orbit", "cleanup"), nil
}

func (r cleanupReceipt) save() error {
	dir, err := historyDir()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if !checkPrivate(dir) {
		return os.ErrPermission
	}
	name := r.At.UTC().Format("20060102T150405.000000000Z") + ".json"
	return savePrivateCache(filepath.Join(dir, name), r)
}

func readHistory() ([]cleanupReceipt, string) {
	dir, err := historyDir()
	if err != nil {
		return nil, "History unavailable"
	}
	if _, err = os.Lstat(dir); os.IsNotExist(err) {
		return nil, ""
	}
	if !checkPrivate(dir) {
		return nil, "History unavailable"
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, "History unavailable"
	}
	var rows []cleanupReceipt
	warning := ""
	for i := len(files) - 1; i >= 0 && len(rows) < 50; i-- {
		f := files[i]
		if !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		info, err := f.Info()
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 4<<20 {
			warning = "Some receipts unavailable"
			continue
		}
		file, err := os.Open(filepath.Join(dir, f.Name()))
		if err != nil {
			warning = "Some receipts unavailable"
			continue
		}
		var r cleanupReceipt
		err = json.NewDecoder(io.LimitReader(file, 4<<20)).Decode(&r)
		file.Close()
		if err != nil || r.At.IsZero() || r.Text == "" || r.Summary == "" {
			warning = "Some receipts unavailable"
			continue
		}
		r.Text, r.Summary = safeLines(r.Text), safe(r.Summary)
		rows = append(rows, r)
	}
	return rows, warning
}

func (b bulkRun) diskChange() string {
	if b.unmeasured > 0 {
		return "Net space unknown · " + quantity(b.unmeasured, "unmeasured tree")
	}
	if b.treesDone == 0 && b.bytes == 0 {
		return "No checkout disk change"
	}
	net := b.removedKiB - (b.bytes+1023)/1024
	if net < 0 {
		return "~" + diskLabel(-net) + " added"
	}
	return "~" + diskLabel(net) + " freed"
}

func (b *bulkRun) checkpoint() {
	r := cleanupReceipt{At: b.started, Text: b.receiptText(), Links: b.links}
	var parts []string
	if b.treesDone > 0 {
		parts = append(parts, quantity(b.treesDone, "tree")+" removed")
	}
	if b.archived > 0 {
		parts = append(parts, fmt.Sprintf("%d archived", b.archived))
	}
	if b.branchesDone > 0 {
		parts = append(parts, fmt.Sprintf("%d deleted", b.branchesDone))
	}
	if b.backups > 0 {
		parts = append(parts, quantity(b.backups, "backup"))
	}
	r.Summary = first(strings.Join(parts, " · "), "No removals")
	if b.treesDone > 0 || b.bytes > 0 {
		r.Summary = b.diskChange() + " · " + r.Summary
	}
	if b.next < len(b.targets) {
		r.Summary = "Incomplete · " + r.Summary
	}
	if b.failed+b.partial+b.skipped() > 0 {
		r.Summary = quantity(b.failed+b.partial+b.skipped(), "issue") + " · " + r.Summary
	}
	b.lastReceipt = r
	b.historyFailed = r.save() != nil
}

func (m *model) historyBrowser() tea.Cmd {
	if m.trees.run != nil || m.trees.marks != nil {
		return nil
	}
	d := &dialog{key: "tree-receipt", target: m.selected(), size: "Loading cleanup history…"}
	m.overlay = d
	last := m.trees.lastReceipt
	return func() tea.Msg {
		rows, warning := readHistory()
		if !last.At.IsZero() {
			rows = slices.DeleteFunc(rows, func(r cleanupReceipt) bool { return r.At.Equal(last.At) })
			rows = append([]cleanupReceipt{last}, rows...)
			slices.SortStableFunc(rows, func(a, b cleanupReceipt) int { return b.At.Compare(a.At) })
			rows = rows[:min(50, len(rows))]
			warning = "Includes unsaved receipt"
		}
		return historyResult{d, rows, warning}
	}
}

func (m *model) applyHistory(v historyResult) {
	if m.overlay != v.dialog {
		return
	}
	d := v.dialog
	d.history = v.receipts
	if len(d.history) == 0 {
		d.size = first(v.warning, "No cleanup history yet")
		return
	}
	d.size = fmt.Sprintf("Cleanup history · %d", len(d.history))
	if v.warning != "" {
		d.size += " · " + v.warning
	}
}

func (d *dialog) historyLines(w, h int) ([]string, string) {
	if len(d.history) == 0 {
		return nil, "Esc Back"
	}
	if d.details {
		lines, _ := d.auditLines(w, h)
		hint := "↑↓ Scroll   Esc History"
		if len(d.history[d.historyIndex].Links) > 0 {
			hint = "R Restore…   " + hint
		}
		return lines, hint
	}
	n := max(1, h-4)
	start := max(0, min(d.index-n/2, len(d.history)-n))
	var lines []string
	for i := start; i < min(start+n, len(d.history)); i++ {
		r := d.history[i]
		prefix := "  "
		if i == d.index {
			prefix = "› "
		}
		lines = append(lines, prefix+r.At.Local().Format("Jan 02 15:04")+"   "+r.Summary)
	}
	hint := "↑↓ Select   Enter Receipt"
	if len(d.history[d.index].Links) > 0 {
		hint += "   R Restore…"
	}
	return lines, hint + "   Esc Back"
}

func (m *model) historyKey(d *dialog, k string) tea.Cmd {
	if len(d.history) == 0 {
		return nil
	}
	if k == "R" || k == "r" {
		i := d.index
		if d.details {
			i = d.historyIndex
		}
		if len(d.history[i].Links) == 0 {
			d.size = "No backups or archives in this run"
			return nil
		}
		if m.trees.loading {
			d.size = "Wait for the current scan before restoring"
			return nil
		}
		return m.browseRecovery(d, d.history[i].Links)
	}
	if d.details {
		if k == "up" || k == "down" || k == "pgup" || k == "pgdown" {
			return m.auditKey(d, k)
		}
		return nil
	}
	box := d.bounds(m.innerWidth(), m.bodyHeight())
	switch k {
	case "enter":
		r := d.history[d.index]
		d.details = true
		d.historyIndex, d.index = d.index, 0
		d.size = "Cleanup · " + r.At.Local().Format("Jan 02 2006 15:04")
		d.input = r.Text
	case "up":
		d.index--
	case "down":
		d.index++
	case "pgup":
		d.index -= max(1, box.height-4)
	case "pgdown":
		d.index += max(1, box.height-4)
	}
	if !d.details {
		d.size = fmt.Sprintf("Cleanup history · %d", len(d.history))
	}
	d.index = max(0, min(d.index, len(d.history)-1))
	return nil
}

func (b bulkRun) estimate(ctx context.Context, t worktree) int64 {
	if t.branchOnly || b.extra != "" || b.started.IsZero() {
		return -1
	}
	if n, ok := b.sizes[t.path]; ok {
		return n
	}
	short, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return diskKiB(short, t.path)
}

func (b *bulkRun) recordStep(t worktree, outcome cleanupOutcome, estimate int64) {
	b.record(t, outcome)
	if !b.started.IsZero() {
		if outcome.treeRemoved {
			if estimate < 0 {
				b.unmeasured++
			} else {
				b.removedKiB += estimate
			}
		}
		if outcome.branchArchived {
			b.links = append(b.links, historyLink{t.root, t.branch, t.head, ""})
		}
		b.checkpoint()
	}
}
