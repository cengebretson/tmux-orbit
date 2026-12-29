package main

import (
	"fmt"
	"strings"

	l "charm.land/lipgloss/v2"
)

type actionGroup struct{ name, color string }

func (c choice) group() actionGroup {
	switch c.key {
	case "pr-files", "pr-checks", "pr-conflict", "pr-thread", "pr-feedback", "pr-ready":
		return actionGroup{"PR actions", accents[pulls]}
	case "review-trees", "review-branches", "pr-reveal", "pr-open", "pr-issue", "enter", "back", "ctrl+p", "ctrl+y":
		return actionGroup{"Navigation", sapphire}
	case "ctrl+g":
		return actionGroup{"Requests", peach}
	case "doctor", "pr-copy", "pr-report", "pr-refresh", "favorite", "copy-path", "copy-branch", "copy-ticket":
		return actionGroup{"Utilities", green}
	case "tree-local-archive", "tree-stop", "tree-bundle", "tree-bulk", "tree-branch", "tree-remove", "tree-delete", "ctrl+x", "ctrl+d":
		return actionGroup{"Danger zone", red}
	default:
		return actionGroup{"Workspace", mauve}
	}
}

var actionIcons = map[string]string{
	"doctor": "✓",
	"enter":  "↵", "back": "󰋚", "ctrl+p": "◫", "ctrl+y": "", "ctrl+g": "✓",
	"new-session": sessionIcon, "new-window": "", "split": "◧", "ctrl+r": "", "rename-pane": "",
	"favorite": "", "copy-path": "", "copy-branch": "", "copy-ticket": "󰓹", "ctrl+x": "×", "ctrl+d": "󰍃",
}

func (d *dialog) headingCount() int {
	n := 0
	for i, c := range d.all {
		if i == 0 || c.group() != d.all[i-1].group() {
			n++
		}
	}
	return n
}

// Reserve space from the unfiltered list so typing never moves the popup.
// Short popups use inline section labels. Search results stay in match order.
func (d *dialog) headings(b dialogBounds) bool {
	return len(d.all) > 1 && b.height >= 4+len(d.all)+d.headingCount() && strings.TrimSpace(d.filter.Value()) == ""
}

// Keyboard selection indexes commands only. Rendering and hit testing share
// this mapping so a heading can never run its first action.
func (d *dialog) paletteIndex(line int, b dialogBounds) (int, bool) {
	pos := line - b.start
	if !d.headings(b) {
		return b.first + pos, false
	}
	for i, c := range d.options {
		if i == 0 || c.group() != d.options[i-1].group() {
			if pos == 0 {
				return i, true
			}
			pos--
		}
		if pos == 0 {
			return i, false
		}
		pos--
	}
	return len(d.options), false
}

func (b dialogBounds) searchRow() int {
	if b.height < 5 {
		return 0
	}
	return 2
}

func (d *dialog) field(b dialogBounds) searchField {
	return searchField{x: 4, width: b.width - 6}.scroll(d.filter)
}

func (d *dialog) paletteLine(i int, b dialogBounds, m *model) string {
	w := b.width - 2
	if i == b.searchRow() {
		f := d.field(b)
		query := paint(f.query, text, surface, true)
		if f.query == "" {
			query = paint("Search actions…", muted, surface, false)
		}
		return m.roundedRow(paint("> ", filterColor('>'), surface, true)+fill(query, f.width, surface), surface, crust)
	}
	if i == 1 && b.height >= 5 {
		title := paint("  Actions  ", mauve, crust, true) + paint(d.target.displayName(), muted, crust, false)
		count := fmt.Sprintf("  %d/%d  ", len(d.options), len(d.all))
		return pair(title, paint(count, muted, crust, false), w, crust)
	}
	j, heading := d.paletteIndex(i, b)
	if i < b.start || j >= len(d.options) {
		if i == b.start && len(d.options) == 0 {
			return fill(paint("  No matches · Ctrl-U clears", muted, crust, false), w, crust)
		}
		return fill("", w, crust)
	}
	item := d.options[j]
	group := item.group()
	if heading {
		title := "  " + group.name + "  "
		return ruledHeading(paint(title, group.color, crust, true), crust, w)
	}
	fg, bg, hint := text, crust, muted
	danger := treeRemoval(item.key) || item.key == "ctrl+x" || item.key == "ctrl+d"
	if danger {
		fg = red
	}
	if d.hover == j+1 {
		bg = surface
	}
	marker := "  "
	if j == d.index {
		marker, fg, bg, hint = "› ", crust, blue, crust
		if danger {
			bg = red
		}
	}
	shortcut := ""
	switch item.key {
	case "back":
		shortcut = "F5"
	case "enter":
		shortcut = "Enter"
	case d.target.createAction():
		shortcut = "Ctrl-N"
	}
	if key, ok := strings.CutPrefix(item.key, "ctrl+"); ok {
		shortcut = "Ctrl-" + strings.ToUpper(key)
	}
	if shortcut != "" {
		if bg == crust {
			shortcut = m.keycap(shortcut, hint, bg)
		} else {
			shortcut = paint(" "+shortcut+" ", hint, bg, true)
		}
	}
	icon := m.icon(actionIcons[item.key])
	if w < 36 {
		icon = ""
	}
	accent := group.color
	if j == d.index {
		accent = fg
	}
	prefix := ""
	if !d.headings(b) && w >= 60 && strings.TrimSpace(d.filter.Value()) == "" && len(d.all) > 1 {
		name := ""
		if j == 0 || j == b.first || d.options[j-1].group() != group {
			name = group.name
		}
		prefix = paint(padded(name, 13), accent, bg, true)
	}
	label := paint(marker, fg, bg, true) + prefix + paint(icon, accent, bg, true) + paint(item.title, fg, bg, j == d.index)
	if l.Width(label)+l.Width(shortcut)+1 > w-4 {
		shortcut = ""
	}
	inner := pair(label, shortcut, w-4, bg)
	return paint(" ", text, crust, false) + m.roundedRow(inner, bg, crust) + paint(" ", text, crust, false)
}
