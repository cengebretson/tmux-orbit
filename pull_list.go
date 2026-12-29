package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Fold only the displayed slice. Overview and reports use the full query.
func (m *model) foldedPullRows(rows []row) []row {
	out := rows[:0]
	for _, r := range rows {
		if !m.pr.folded[r.section] {
			out = append(out, r)
			continue
		}
		if len(out) == 0 || out[len(out)-1].section != r.section {
			out = append(out, row{key: fmt.Sprintf("pr-group:%d", r.section), folded: true, section: r.section, summary: r.pr.Repository})
		}
		group := &out[len(out)-1]
		if group.summary != r.pr.Repository {
			group.summary = ""
		}
		group.count++
	}
	return out
}

// Preserve GitHub's hue on the dark background. Raise low-luma text
// toward white so even a black repository label stays readable.
func (p *pullRequest) labelTone(name string) (string, string) {
	hex := strings.TrimPrefix(p.LabelColors[name], "#")
	if n, err := strconv.ParseUint(hex, 16, 24); len(hex) == 6 && err == nil {
		base := "#" + hex
		fg := base
		luma := .299*float64(n>>16) + .587*float64(n>>8&255) + .114*float64(n&255)
		if luma < 160 {
			fg = widgetBlend(base, "#ffffff", (160-luma)/(255-luma))
		}
		return fg, widgetBlend(mantle, base, .16)
	}
	// Name-based colors also work with old cache entries and custom reports.
	colors := [...]string{blue, mauve, green, peach}
	var hash uint32
	for _, ch := range name {
		hash = hash*31 + uint32(ch)
	}
	fg := colors[hash%uint32(len(colors))]
	return fg, tint(fg)
}

func (m *model) listTags(p *pullRequest, room int, bg string) string {
	if p == nil {
		return ""
	}
	labels := p.Labels
	var result string
	for i, label := range labels {
		remaining := len(labels) - i
		reserve := 0
		if remaining > 1 {
			reserve = l.Width(fmt.Sprintf(" +%d", remaining-1))
		}
		label = safe(label)
		if l.Width(label)+3+reserve > room {
			more := fmt.Sprintf(" +%d", remaining)
			if l.Width(more) <= room {
				result += paint(more, muted, bg, false)
			}
			break
		}
		fg, shade := p.labelTone(labels[i])
		chip := paint(" ", muted, bg, false) + m.pill(label, fg, shade, bg)
		result += chip
		room -= l.Width(chip)
	}
	return result
}

func treeTitle(branch string) string {
	name := branch
	if kind, rest, ok := strings.Cut(name, "/"); ok {
		switch kind {
		case "feature", "fix", "bugfix", "chore", "hotfix":
			name = rest
		}
	}
	if key := issuePattern.FindString(name); key != "" && strings.HasPrefix(name, key) {
		name = strings.TrimLeft(name[len(key):], "-_/")
	}
	name = strings.TrimSpace(strings.NewReplacer("-", " ", "_", " ").Replace(name))
	if name == "" {
		return branch
	}
	ch, n := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(ch)) + name[n:]
}

func (m *model) pullListEntry(r row, w int, on bool, c pullColumns) []string {
	bg := mantle
	if on {
		bg = surface
	} else if r.key == m.hoverKey {
		bg = tint(blue)
	}
	var title, status, color, age, ref, repo string

	if t := r.tree; t != nil {
		ref = safe(first(t.branch, filepath.Base(t.path)))
		title = treeTitle(ref)
		var parts []string
		if r.running {
			parts = append(parts, "Working")
		}
		if key := issuePattern.FindString(ref); key != "" && !strings.Contains(title, key) {
			parts = append(parts, strings.ToUpper(key))
		}
		if t.branchOnly {
			parts = append(parts, "Branch")
		} else {
			parts = append(parts, "Worktree")
		}
		if t.branchOnly && r.section == readyGroup {
			parts = append(parts, t.evidence())
		}
		if size := m.trees.sizes[t.path]; size != "" && (r.section != readyGroup || m.trees.overviewSize.label == "" || m.cur().input.Value() != "") {
			parts = append(parts, size)
		}
		ref = strings.Join(parts, " · ")
		repo = safe(filepath.Base(first(t.repo, t.root)))
		status, color = safe(r.summary), treeGroups[r.section].color
		if t.committed > 0 {
			age = m.elapsed(t.committed)
		}
		if m.showTreeMark(r) {
			mark := "[ ] "
			if _, ok := m.trees.marks[r.key]; ok {
				mark = "[x] "
			}
			title = mark + title
		}
	} else {
		p := r.pr
		title = pullTitle(safe(p.Title), safe(p.Jira.Key))
		ref = fmt.Sprintf("#%d", p.Number)
		if p.Jira.Key != "" {
			ref += " · " + safe(p.Jira.Key)
		}
		if p.ForReview && p.Author != "" {
			ref += " · @" + safe(p.Author)
		}
		if p.Change != "" {
			ref += " · " + safe(p.Change)
		}
		repo, age = c.names[p.Repository], m.pullAge(p)
		status, color = p.status()
	}

	badge := m.listStatus(status, color, bg, r.tree == nil && (color == red || color == peach))
	prefix := paint("  ", muted, bg, false)
	if on {
		prefix = paint("▎ ", sapphire, bg, true)
	}
	line := pair(paint(title, text, bg, on), paint("  ", muted, bg, false)+badge, w-3, bg)
	meta := ref
	if c.shared == "" && repo != "" {
		meta += " · " + repo
	}
	if age != "" {
		meta += " · " + age
	}
	if r.id != "" && r.sname != "" {
		meta += " · " + safe(r.sname)
	}
	room := w - 3
	if r.pr != nil && len(r.pr.Labels) > 0 {
		room -= l.Width(fmt.Sprintf(" +%d", len(r.pr.Labels)))
	}
	meta = ansi.Truncate(meta, room, "…")
	info := paint(meta, muted, bg, false) + m.listTags(r.pr, w-3-l.Width(meta), bg)
	return []string{prefix + line + paint(" ", text, bg, false), prefix + fill(info, w-2, bg)}
}

func (m *model) listStatus(label, color, bg string, alert bool) string {
	if alert {
		return m.pill(label, color, tint(color), bg)
	}
	return paint(" "+label+" ", color, bg, false)
}

func (m *model) showTreeMark(r row) bool {
	return m.trees.marks != nil && !m.trees.loading && m.trees.run == nil && m.markable(r)
}
