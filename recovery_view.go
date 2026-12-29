package main

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type recoveryList struct {
	dialog  *dialog
	rows    []recovery
	warning string
}

func (m *model) recoveryBrowser() tea.Cmd {
	return m.browseRecovery(nil, nil)
}
func (m *model) browseRecovery(parent *dialog, links []historyLink) tea.Cmd {
	if m.trees.run != nil || m.trees.loading || m.trees.marks != nil {
		return nil
	}
	d := &dialog{parent: parent, target: m.selected(), key: "tree-recovery", size: "Reading recovery records…"}
	m.overlay = d
	var roots []string
	for _, list := range [][]worktree{m.trees.items, m.trees.branches} {
		for _, t := range list {
			if t.root != "" {
				roots = append(roots, t.root)
			}
		}
	}
	slices.Sort(roots)
	return func() tea.Msg {
		v := recoveryList{dialog: d}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		for _, root := range slices.Compact(roots) {
			rows, err := recoveries(ctx, root)
			if err != nil {
				v.warning = "Some records unavailable"
			}
			for _, r := range rows {
				if parent == nil || slices.Contains(links, recoveryKeyFor(r)) {
					v.rows = append(v.rows, r)
				}
			}
		}
		if parent != nil && len(v.rows) == 0 {
			v.warning = "No matching records in current repositories"
		}
		return v
	}
}
func (d *dialog) filterRecovery(query string) {
	if len(query) > 160 {
		return
	}
	d.input = safe(query)
	d.index = 0
	d.records = nil
	for _, v := range d.allRecords {
		if strings.Contains(strings.ToLower(v.branch+" "+v.oid+" "+v.root+" "+v.file), strings.ToLower(d.input)) {
			d.records = append(d.records, v)
		}
	}
	d.size = "Recovery · " + first(d.input, "type to search")
}
func (d *dialog) recoveryLines(w, h int) ([]string, string) {
	if d.key == "tree-receipt" {
		return d.historyLines(w, h)
	}
	if len(d.records) == 0 {
		if len(d.allRecords) > 0 {
			return []string{"No matching records"}, "Ctrl-U Clear   Esc Back"
		}
		return nil, "Esc Back"
	}
	entry := d.records[d.index]
	if d.confirm {
		info := "Create branch " + entry.branch + "\n" + entry.root + "\n" + entry.ref
		if entry.file != "" {
			info = "Extract working files to a new ~/orbit-restored-* folder\n" + entry.branch + " · " + entry.oid[:12] + "\n" + entry.file + "\nMay contain secrets and symbolic links."
		}
		lines := strings.Split(ansi.Hardwrap(safeLines(info), max(1, w-4), true), "\n")
		if len(lines) > h-4 || w < 40 {
			return []string{"Enlarge to confirm"}, "Esc Cancel"
		}
		return lines, "y Restore   ·   Esc Cancel"
	}
	n := max(1, h-4)
	start := max(0, min(d.index-n/2, len(d.records)-n))
	var lines []string
	for i := start; i < min(start+n, len(d.records)); i++ {
		v := d.records[i]
		prefix := "  "
		if i == d.index {
			prefix = "› "
		}
		label := "Branch  " + v.oid[:8]
		if v.file != "" {
			label = "Files   " + filepath.Base(v.file)[:min(16, len(filepath.Base(v.file)))] + " " + diskLabel((v.bytes+1023)/1024)
		}
		lines = append(lines, safe(prefix+label+"  "+filepath.Base(v.root)+" / "+v.branch))
	}
	return lines, fmt.Sprintf("%d/%d   ↑↓ Select   Enter Review   Esc Back", d.index+1, len(d.records))
}
func (m *model) recoveryKey(d *dialog, k string) tea.Cmd {
	if d.key == "tree-receipt" {
		return m.historyKey(d, k)
	}
	if len(d.records) == 0 {
		return nil
	}
	box := d.bounds(m.innerWidth(), m.bodyHeight())
	if d.confirm {
		_, hint := d.recoveryLines(box.width, box.height)
		if k == "y" && strings.HasPrefix(hint, "y ") && !m.trees.loading && m.err == nil {
			v := d.records[d.index]
			return m.startCleanup(bulkRun{extra: "restore", restore: v, targets: []worktree{{root: v.root, branch: v.branch}}})
		}
		return nil
	}
	switch k {
	case "enter":
		d.confirm = true
	case "down":
		d.index++
	case "up":
		d.index--
	case "pgdown":
		d.index += max(1, box.height-4)
	case "pgup":
		d.index -= max(1, box.height-4)
	}
	d.index = max(0, min(d.index, len(d.records)-1))
	return nil
}
func (d *dialog) reportPanel() bool { return d.key == "tree-recovery" || d.key == "tree-receipt" }
