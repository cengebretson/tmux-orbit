package main

import (
	"fmt"
	"path/filepath"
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

func (m *model) listTags(labels []string, room int, bg string) string {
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
		// Stable tones keep the same tag recognizable across PRs.
		colors := [...]string{blue, mauve, green, peach}
		hash := uint32(0)
		for _, ch := range label {
			hash = hash*31 + uint32(ch)
		}
		color := colors[int(hash%uint32(len(colors)))]
		chip := paint(" ", muted, bg, false) + m.pill(label, color, tint(color), bg)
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
	var labels []string
	if t := r.tree; t != nil {
		ref = safe(first(t.branch, filepath.Base(t.path)))
		title = treeTitle(ref)
		repo = safe(filepath.Base(first(t.repo, t.root)))
		status, color = safe(r.summary), treeGroups[r.section].color
		if t.committed > 0 {
			age = m.elapsed(t.committed)
		}
		if m.trees.marks != nil && r.section == readyGroup {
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
		repo, age = c.names[p.Repository], m.pullAge(p)
		status, color = p.status()
	}
	if r.pr != nil {
		labels = r.pr.Labels
	}
	badge := paint("● "+status, color, bg, false)
	if color == red || color == peach {
		badge = m.pill(status, color, tint(color), bg)
	}
	prefix := paint("  ", muted, bg, false)
	if on {
		prefix = paint("▎ ", sapphire, bg, true)
	}
	line := pair(paint(title, text, bg, true), paint("  ", muted, bg, false)+badge, w-3, bg)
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
	if len(labels) > 0 {
		room -= l.Width(fmt.Sprintf(" +%d", len(labels)))
	}
	meta = ansi.Truncate(meta, room, "…")
	info := paint(meta, muted, bg, false) + m.listTags(labels, w-3-l.Width(meta), bg)
	return []string{prefix + line + paint(" ", text, bg, false), prefix + fill(info, w-2, bg)}
}
