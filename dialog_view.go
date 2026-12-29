package main

import (
	"fmt"
	"strings"

	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type dialogBounds struct{ x, y, width, height, first, start int }

func (d *dialog) treeLines(w int) []string {
	t := d.target.tree
	lines := []string{d.title()}
	fields := []string{t.branch, first(t.path, t.root), fmt.Sprintf("%s  ·  %.12s", t.evidence(), t.head)}
	if d.key == "tree-local-archive" {
		fields = append(fields, "Unpublished commits · remove local branch name only", "Keep history under "+t.archiveRef())
	}
	if d.key == "tree-backup" {
		fields = append(fields, "Private ZIP in Git directory · includes ignored files and secrets · excludes .git and staged-only versions")
	}
	if d.key == "tree-stop" {
		fields = append(fields, t.activity, "May affect other users of these containers", first(t.hook, t.names))
	}
	if t.archiveOnly() {
		fields = append(fields, "Recover from "+t.archiveRef())
	}
	if notice := t.copyNotice(); notice != "" {
		fields = append(fields, notice)
	}
	for _, s := range append(fields, "Local only  ·  y Confirm  /  Esc Cancel") {
		lines = append(lines, strings.Split(ansi.Hardwrap(safe(s), max(1, w-4), true), "\n")...)
	}
	return lines
}
func (d *dialog) treeFits(w, h int) bool {
	return w >= 42 && h >= len(d.treeLines(min(96, w-2)))+2
}

func (d *dialog) bounds(w, h int) dialogBounds {
	width := min(68, w-2)
	n, start := min(h, 6), 3
	if d.key == "doctor" {
		width = min(86, w-2)
		n = min(h, max(7, len(d.doctor.lines(width-2))+4))
	} else if d.key == "tree-bulk" || d.key == "tree-audit" || d.reportPanel() {
		width = min(96, w-2)
		n = h
		if d.key == "tree-bulk" {
			lines, _ := d.bulkLines(width, h)
			n = min(h, len(lines)+2)
		}
	} else if treeRemoval(d.key) {
		width = min(96, w-2)
		n = min(h, len(d.treeLines(width))+2)
	}
	if d.key == "ctrl+k" {
		if h < 5 {
			start = 1
		}
		count := len(d.all)
		if count > 1 && count+4+d.headingCount() <= h {
			count += d.headingCount()
		}
		n = min(h, max(6, start+count+1))
	}
	return dialogBounds{(w - width) / 2, (h - n) / 2, width, n, max(0, d.index-max(1, n-start-1)+1), start}
}

func (d *dialog) render(body []string, w int, m *model) {
	box := d.bounds(w, len(body))
	width, n := box.width, box.height
	color := mauve
	var cleanup []string
	if d.key == "tree-bulk" {
		cleanup, _ = d.bulkLines(width, n)
		if width < 44 || n < 6 || (d.bundle && width < 54) || (m.trees.unified && len(d.targets) > 1 && width < 54) {
			cleanup = []string{"Enlarge to confirm · Esc back"}
		}
	} else if treeRemoval(d.key) {
		cleanup = d.treeLines(width)
		if !d.treeFits(w, len(body)) {
			cleanup = []string{"Enlarge to confirm · Esc back"}
		}
	}
	if treeRemoval(d.key) || d.key == "ctrl+x" || d.key == "ctrl+d" {
		color = red
	}
	var audit []string
	var reportHint string
	if d.reportPanel() {
		audit, reportHint = d.recoveryLines(width, n)
		color = sapphire
	}
	if d.key == "tree-audit" {
		audit, _ = d.auditLines(width, n)
		color = sapphire
	}
	if d.key == "doctor" {
		color = sapphire
		audit = d.doctor.page(width-2, n, d.index)
	}
	panel := make([]string, n)
	line := func(i int, s string) { panel[i] = s }
	line(0, paint("╭"+strings.Repeat("─", width-2)+"╮", color, crust, false))
	line(n-1, paint("╰"+strings.Repeat("─", width-2)+"╯", color, crust, false))
	rail := paint("│", color, crust, false)
	if d.key == "ctrl+k" && n < 5 {
		line(0, rail+d.paletteLine(0, box, m)+rail)
	}
	for i := 1; i < n-1; i++ {
		if d.key == "doctor" {
			line(i, rail+fill(audit[i-1], width-2, crust)+rail)
			continue
		}
		if d.reportPanel() {
			s, fg := d.size, sapphire
			if i == n-2 {
				s, fg = reportHint, peach
			} else if i > 1 {
				s, fg = "", text
				if i-2 < len(audit) {
					s = audit[i-2]
				}
				if strings.HasPrefix(s, "› ") {
					fg = green
				}
			}
			line(i, rail+fill(paint(" "+s, fg, crust, i == 1 || fg == green), width-2, crust)+rail)
			continue
		}
		if d.key == "tree-audit" {
			s, fg := d.size, sapphire
			if n < 5 {
				s = "Enlarge · Esc back"
			} else if i == n-2 {
				label := " Copy to clipboard "
				if width >= 44 {
					label += " [Enter] "
				}
				line(i, rail+m.roundedRow(fill(paint(label, crust, sapphire, true), width-4, sapphire), sapphire, crust)+rail)
				continue
			} else if i > 1 {
				s = ""
				fg = text
				if i-2 < len(audit) {
					s = audit[i-2]
				}
			}
			line(i, rail+fill(paint(" "+s, fg, crust, i == 1), width-2, crust)+rail)
			continue
		}
		if d.key == "ctrl+k" {
			line(i, rail+d.paletteLine(i, box, m)+rail)
			continue
		}
		fg, bg := text, crust
		s := ""
		switch {
		case cleanup != nil:
			if i <= len(cleanup) {
				s = cleanup[i-1]
			}
			if i == 1 {
				fg = red
			} else if d.key == "tree-bulk" {
				switch {
				case i == 2:
					fg = sapphire
				case i == len(cleanup):
					fg = peach
				case strings.HasPrefix(s, "    PR #"):
					fg = green
				case strings.HasPrefix(s, "    Remove duplicate"), strings.HasPrefix(s, "    Discard generated"):
					fg = peach
				case strings.HasPrefix(s, "    "):
					fg = muted
				default:
					fg = text
				}
			}
		case i == 1:
			s = d.title()
			fg = color
		case i == 2:
			s = d.target.actionTarget(d.key).displayName()
			fg = muted
		default:
			if i == 3 && d.editing() {
				s = "› " + d.input + "▏"
				bg = surface
			} else if i == 4 || i == 3 && !d.editing() {
				s = d.target.scopeText(d.key)
				fg = muted
			}
		}
		row := fill(paint(" "+s, fg, bg, i == 1), width-2, bg)
		if bg != crust {
			row = m.roundedRow(fill(paint(" "+s, fg, bg, bg == blue), width-4, bg), bg, crust)
		}
		line(i, rail+row+rail)
	}

	backdrop := paint(ansi.Strip(strings.Join(body, "\n")), edge, crust, false)
	layers := l.NewCompositor(l.NewLayer(backdrop))
	layers.AddLayers(l.NewLayer(strings.Join(panel, "\n")).X(box.x).Y(box.y).Z(1))
	copy(body, strings.Split(layers.Render(), "\n"))
}
