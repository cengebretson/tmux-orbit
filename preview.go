package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m *model) details(w, h int) []string {
	r := m.selected()
	if r.cleanup != nil {
		return r.cleanup.details(w, h)
	}
	if r.tree != nil {
		return m.treeDetails(r, w, h)
	}
	if r.pr != nil {
		return m.pullDetails(r, w, h)
	}
	var lines []string
	query := m.rowSearch(r.pane)
	add := func(s, c string, b bool) {
		lines = append(lines, fill(query.highlight("  "+s, c, mantle, b), w, mantle))
	}
	terminalLine := func(s, fg string) {
		lines = append(lines, fill(paint("  "+s, fg, mantle, false), w-2, mantle)+paint("  ", text, mantle, false))
	}
	if h >= 10 && !m.terminal {
		add("", text, false)
	}
	heading := func(s string) {
		color, icon := mauve, "󰋚"
		switch s {
		case "Directory":
			color, icon = peach, "󰉋"
		case "Project":
			color, icon = accents[pulls], ""
		case "Git":
			color, icon = green, "󰊢"
		}
		if h >= 19 {
			add("", text, false)
		}
		if s == "Project" && m.saved == nil {
			if p := m.panePull(r); p != nil && p.Jira.Key != "" {
				s += "  ·  " + safe(strings.TrimSpace(p.Jira.Key+"  "+p.Jira.Status))
			}
		}
		label := "  " + m.icon(icon) + s + "  "
		lines = append(lines, ruledHeading(paint(label, color, mantle, true), mantle, w))
	}
	wrap := func(s string, bold bool) {
		if s != "" {
			for _, line := range strings.Split(ansi.Hardwrap(s, w-4, true), "\n") {
				add(line, text, bold)
			}
		}
	}
	metadata := func(label, value string) {
		if value == "" {
			return
		}
		prefix := fmt.Sprintf("  %-10s", label)
		for _, part := range strings.Split(ansi.Hardwrap(value, max(1, w-14), true), "\n") {
			lines = append(lines, fill(paint(prefix, muted, mantle, false)+paint(part, text, mantle, false), w, mantle))
			prefix = "            "
		}
	}
	if r.key == "" {
		add("", text, false)
		if m.tab == pulls && len(m.list) > 0 && m.list[m.cur().index].folded {
			add("Group collapsed", muted, true)
			add("Enter to expand", sapphire, false)
		} else {
			add("No selection", muted, false)
		}
	} else if m.terminal {
		for _, line := range strings.Split(first(m.capture, "Reading pane…"), "\n") {
			terminalLine(line, text)
		}
	} else if r.hasChildren() {
		lines = append(lines, m.workspaceDetails(r, w, h)...)
		if p := m.panePull(r); p != nil {
			heading("Project")
			lines = append(lines, m.projectLines(r, p, w)...)
		}
	} else {
		add(m.previewLocation(r.pane, w-4), muted, false)
		if m.tab == workspace && r.kind == leaf {
			lines = append(lines, m.windowMap(r, w, h)...)
		}
		reason := r.requestReason()
		if m.tab == recent || m.tab == overview && r.section == away {
			reason = ""
			add(r.history.timestamp(), muted, false)
			wrap(r.history.title(), true)
			if reason := r.history.detail(); reason != "" {
				wrap(reason, false)
			}
			heading("Current pane")
		}
		prominent := reason != "" && (r.state == "input" || r.state == "review" || r.state == "blocked")
		if prominent {
			lines = append(lines, questionLines(reason, w, hue(r.pane))...)
		}
		project := projectName(r.project)
		wrap(project, true)
		if r.task != project && (!prominent || r.task != reason) {
			wrap(r.task, true)
		}
		if r.activity != r.task && r.activity != project && (!prominent || r.activity != reason) {
			wrap(r.activity, project == "" && r.task == "")
		}
		if r.running && r.state != "" && r.started > 0 {
			add("Turn duration  "+m.elapsed(r.started), muted, false)
		}
		if m.tab == overview && r.section == completed && r.state == "" {
			summary := first(readable(r.clear.reason), r.clear.state)
			if summary == r.task || summary == r.activity || summary == reason {
				summary = r.clear.state
			}
			wrap(summary+" · Cleared "+m.elapsed(r.clear.at)+" ago", false)
		}
		if !prominent && reason != r.task && reason != r.activity {
			wrap(reason, false)
		}
		linked := m.panePull(r)
		if linked != nil {
			heading("Project")
			lines = append(lines, m.projectLines(r, linked, w)...)
		}
		if r.path != "" && (linked == nil || m.saved != nil) {
			heading("Directory")
			wrap(shortPath(r.path), false)
		}
		if linked == nil && m.repo.root != "" {
			heading("Git")
			metadata("Worktree", m.repo.root)
			metadata("Branch", m.repo.branch)
			metadata("PR / CI", r.cachedPR)
		}
		events := r.events
		if m.tab == recent && (m.cur().input.Value() != "" || m.historyRange != 0) {
			events = nil
			for _, row := range m.list {
				if row.id == r.id {
					events = append(events, row.history)
				}
			}
		}
		if len(events) > 0 {
			label := "Timeline"
			more := len(events) > 3
			for _, e := range events {
				more = more || e.count > 1
			}
			if more {
				if m.expandedHistory {
					label += "   Ctrl-E collapse"
				} else {
					label += "   Ctrl-E expand"
				}
			}
			heading(label)
			if !m.expandedHistory {
				events = events[:min(3, len(events))]
			}
		}
		for i, e := range events {
			edge := "├─"
			if i == len(events)-1 {
				edge = "╰─"
			}
			label := e.label
			if e.count > 1 && !m.expandedHistory {
				label += fmt.Sprintf(" ×%d", e.count)
			}
			times := []int64{e.at}
			if m.expandedHistory {
				times = append(times, e.repeats...)
			}
			for j, at := range times {
				branch := edge
				if j < len(times)-1 {
					branch = "├─"
				}
				tone := hue(pane{state: e.kind})
				if strings.Contains(label, "cleared") || strings.HasPrefix(label, "Acknowledged") {
					tone = green
				}
				node := paint("  "+branch, edge, mantle, false) + paint("● ", tone, mantle, true)
				age := paint(fmt.Sprintf("%4s  ", m.elapsed(at)), muted, mantle, false)
				lines = append(lines, fill(node+age+query.highlight(label, text, mantle, false, '#'), w, mantle))
			}
		}
	}
	for len(lines) < h {
		add("", text, false)
	}
	return lines
}
