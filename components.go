package main

import (
	"strings"

	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *model) listStatus(label, color, bg string, alert bool) string {
	if alert {
		return m.pill(label, color, tint(color), bg)
	}
	return paint(" "+label+" ", color, bg, false)
}

// The label is styled by the caller, including its trailing gap.
func ruledHeading(label, bg string, w int) string {
	rule := strings.Repeat("─", max(0, w-l.Width(label)-2))
	return fill(label+paint(rule, edge, bg, false), w, bg)
}

func (m *model) keycap(key, fg, bg string) string {
	return m.pill(key, fg, surface, bg)
}

func (m *model) pullLabel(p *pullRequest, label, bg string, limit int) string {
	fg, shade := p.labelTone(label)
	return m.pill(ansi.Truncate(safe(label), limit, "…"), fg, shade, bg)
}

func listMetadata(parts ...string) string {
	var out []string
	for _, s := range parts {
		if s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, " · ")
}
