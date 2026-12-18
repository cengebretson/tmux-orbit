package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	l "charm.land/lipgloss/v2"
)

type overviewSection int

const (
	attention overviewSection = iota
	pinnedAgents
	inProgress
	away
	completed
	housekeeping
	idlePanes
	sessions
	sectionCount
)

var sections = []struct{ name, accent string }{
	{"Needs attention", peach}, {"Pinned", lavender}, {"Working now", sapphire}, {"Since you were away", sapphire}, {"Recently completed", green}, {"Housekeeping", accents[pulls]}, {"Idle panes", muted}, {"Sessions & projects", lavender},
}

func completionTime(p pane) int64 {
	return p.completionEvent().at
}

// Clearing a marker later must not restart its lifetime in Overview.
func (p pane) completionEvent() event {
	at, reason := p.clear.at, p.completionReason()
	if p.state == "done" {
		at = p.mark.updated
	}
	for _, e := range p.events {
		if e.kind != "done" || e.change == "" {
			continue
		}
		if e.reason == reason && (e.at == at || p.state == "" && e.at <= at) {
			return e
		}
		break
	}
	return event{at: at, kind: "done", reason: reason}
}

func completionExpired(now, at int64, reason string) bool {
	lifetime := 12 * time.Hour
	if reason == "command_finished" {
		lifetime = time.Hour
	}
	return at > 0 && now-at >= int64(lifetime/time.Second)
}

func (p pane) completionReason() string {
	if p.state == "done" {
		return p.mark.reason
	}
	return p.clear.reason
}

// Keep each pane in one section. Filter before deduplicating so a search
// for a linked session jumps through the matching parent.
func overviewRows(ps []pane, matches func(pane) bool, paneSearch bool) []row {
	var filtered []pane
	var workspaces []row
	bySession := map[string]int{}
	projects := map[string][]string{}
	seen := map[[2]string]bool{}
	windows := map[[2]string]bool{}
	for _, p := range ps {
		if matches(p) {
			filtered = append(filtered, p)
			if _, ok := bySession[p.session]; !ok {
				bySession[p.session] = len(workspaces)
				workspaces = append(workspaces, row{pane: p, kind: session, key: p.session, section: sessions})
			}
		}
		if key := [2]string{p.session, p.project}; p.project != "" && !seen[key] {
			seen[key] = true
			projects[p.session] = append(projects[p.session], projectName(p.project))
		}
		windows[[2]string{p.session, p.window}] = true
	}
	for key := range windows {
		if i, ok := bySession[key[0]]; ok {
			workspaces[i].count++
		}
	}
	for i, r := range workspaces {
		workspaces[i].summary = strings.Join(projects[r.session], " · ")
	}
	var out, done []row
	for _, r := range inboxRows(filtered, pending) {
		if r.state == "done" {
			r.section = completed
			done = append(done, r)
		} else {
			r.section = attention
			out = append(out, r)
		}
	}
	pinned := map[string]bool{}
	agentsHere := agents(filtered)
	for _, r := range agentsHere {
		if r.favorite && (r.status() == "Idle" || r.status() == "Working") {
			pinned[r.id] = true
			r.section = pinnedAgents
			out = append(out, r)
		}
	}
	for _, r := range agentsHere {
		if !pinned[r.id] && r.status() == "Working" {
			r.section = inProgress
			out = append(out, r)
		}
	}
	for _, r := range inboxRows(filtered, recent) {
		if !pinned[r.id] && !paneSearch && r.clear.state == "done" && r.state == "" && !r.running && r.mark.until == 0 {
			r.section = completed
			done = append(done, r)
		}
	}
	sort.SliceStable(done, func(i, j int) bool { return completionTime(done[i].pane) > completionTime(done[j].pane) })
	out = append(out, done...)
	if paneSearch {
		seenPanes := map[string]bool{}
		for _, p := range filtered {
			if !pinned[p.id] && p.status() == "Idle" && !seenPanes[p.id] {
				seenPanes[p.id] = true
				out = append(out, row{pane: p, kind: leaf, key: p.id, section: idlePanes})
			}
		}
		return out
	}
	return append(out, workspaces...)
}

func (m *model) sectionName(section overviewSection) string {
	if m.pr.provider != "" {
		switch section {
		case attention:
			return "Needs you"
		case inProgress:
			return "In progress"
		case completed:
			return "Completed & ready"
		}
	}
	return sections[section].name
}

func (m *model) overviewHeading(i, w int) string {
	r := m.list[i]
	s := sections[r.section]
	s.name = m.sectionName(r.section)
	arrow := m.disclosure(r.folded)
	if r.folded && i == m.cur().index {
		label := fmt.Sprintf(" %s %s  %d   ·   Enter to expand", arrow, s.name, m.totals[r.section])
		return m.roundedRow(fill(paint(label, s.accent, surface, true), w-2, surface), surface, mantle)
	}
	if m.pr.provider != "" && w >= 36 {
		label := paint(" "+arrow+" "+s.name+"  ", s.accent, mantle, true)
		if r.section != housekeeping {
			label += m.pill(fmt.Sprint(m.totals[r.section]), s.accent, surface, mantle)
		}
		return fill(label+paint("  "+strings.Repeat("─", max(0, w-l.Width(label)-4)), edge, mantle, false), w, mantle)
	}
	label := fmt.Sprintf(" %s %s  %d  ", arrow, s.name, m.totals[r.section])
	return fill(paint(label, s.accent, mantle, true)+paint(strings.Repeat("─", max(0, w-l.Width(label)-2)), edge, mantle, false), w, mantle)
}

// A clear receipt stores the reason but no historical task snapshot.
// Keep specific outcomes. For generic events show the pane's current context.
func completionContext(p pane) string {
	reason := p.completionReason()
	project := projectName(p.project)
	title := strings.TrimSpace(readable(reason))
	if p.state == "" && p.started > p.clear.at {
		// A later turn may have replaced the task and project.
		return first(title, "Done")
	}
	switch strings.ToLower(title) {
	case "", "done", "task completed", "response ready", "command finished":
		title = first(p.task, project, p.label, title, "Done")
	}
	if key := ticketKey.FindString(project); key != "" && !strings.Contains(title, key) {
		title = key + " · " + title
	}
	return title
}

func (m *model) completionWindow(p pane, multi bool, width int) string {
	if multi {
		return m.previewLocation(p, width)
	}
	prefix := p.index + " "
	if p.index == "" {
		prefix = ""
	} else if digit := m.windowDigit(p.index, p.current); digit != "" {
		prefix = digit + "  "
	}
	return prefix + first(p.wname, p.sname, p.agent)
}

func (m *model) overviewLine(r row, w int, on bool, cols listColumns) string {
	if r.section == away && r.pr == nil {
		return m.historyLine(r, w, on, cols)
	}
	bg := m.rowBackground(r)
	if on {
		bg = surface
	} else if r.key == m.hoverKey {
		bg = tint(blue)
	}
	if r.overviewItem() {
		return m.overviewItemLine(r, w, on, bg)
	}
	tone := sections[r.section].accent
	name := m.identity(r.pane)
	context := first(r.task, projectName(r.project), r.activity)
	status, age, _ := m.badge(r.pane)
	switch r.section {
	case pinnedAgents:
		tone = hue(r.pane)
	case attention:
		tone = hue(r.pane)
		context = first(r.requestReason(), context)
	case completed:
		status, _, _ = m.badge(pane{state: "done"})
		age = m.elapsed(completionTime(r.pane))
		name = m.completionWindow(r.pane, cols.multiSession, cols.completion)
		context = completionContext(r.pane)
	case sessions:
		name = m.identityTitle(r)
		context = r.summary
		status, age = quantity(r.count, "window"), ""
	}
	if r.kind == leaf && r.section != completed {
		if context == r.wname {
			context = ""
		}
		if m.pr.provider != "" && !m.compact && w >= 48 {
			if key, slug, ok := strings.Cut(projectName(r.project), " · "); ok && ticketKey.MatchString(key) {
				name = m.icon("󰚩") + key
				if r.agent == "Claude" {
					name = m.icon("✳") + key
				}
				if r.section == inProgress {
					status = first(r.agent, status)
				}
				if context == projectName(r.project) {
					context = slug
				}
			}
			context = first(context, r.location())
		} else if !m.compact && context != "" {
			context = padded(r.location(), cols.location) + "  " + context
		} else {
			context = r.location()
		}
	}
	if r.kind == leaf && r.summary != "" {
		context = r.summary + "  ·  " + context
	}
	timing := status
	if r.kind == leaf {
		if r.section == completed {
			name = padded(name, cols.completion)
		} else {
			name = padded(name, cols.agent)
		}
		timing = cols.timing(status, age, w)
	}
	right := m.timing(r.pane, timing, age, tone, bg, true)
	if w < 46 && r.kind == leaf {
		right = paint(" "+first(age, status), m.ageTone(r.pane, tone), bg, true)
	}
	query := m.rowSearch(r.pane)
	nameField := byte('@')
	if r.kind == session || r.section == completed {
		nameField = '/'
	}
	if r.section == completed && w >= 52 {
		context = m.agentIcon(r.pane) + context
	}
	left := query.highlight(" "+name, text, bg, on, nameField)
	if m.compact && r.kind == session {
		context = ""
	}
	if context != "" {
		if r.section == completed {
			left += query.highlight("  "+context, text, bg, on)
		} else {
			left += query.highlight("   "+context, muted, bg, false, '/')
		}
	}
	return m.roundedRow(pair(left, right, w-2, bg), bg, mantle)
}

var activityHours = [...]int64{12, 24, 1, 3, 6}

func (m *model) rangeLabel() string {
	label := fmt.Sprintf("%2dh ↻", activityHours[m.activityRange])
	if m.curve {
		return m.pill(label, "#a7f3ff", "#263d51", mantle)
	}
	return paint(label, sapphire, mantle, true)
}

// Twelve equal rolling buckets, oldest first, from retained pane history.
func activityBins(ps []pane, now, hours int64) [12]int {
	var bins [12]int
	span := hours * 3600
	step := span / int64(len(bins))
	seen := map[string]bool{}
	count := func(at int64) {
		age := now - at
		if at > 0 && age >= 0 && age < span {
			bins[int64(len(bins))-1-age/step]++
		}
	}
	for _, p := range ps {
		if seen[p.id] {
			continue
		}
		seen[p.id] = true
		for _, e := range p.events {
			count(e.at)
			for _, at := range e.repeats {
				count(at)
			}
		}
	}
	return bins
}

func (m *model) overviewActivity(w int) string {
	bins := activityBins(m.ps, m.now.Unix(), activityHours[m.activityRange])
	peak, total := 1, 0
	for _, n := range bins {
		peak = max(peak, n)
		total += n
	}
	label := fmt.Sprintf("  %d / ", total)
	if m.curve {
		// The selector's two caps take the place of the slash and space.
		label = fmt.Sprintf("  %d ", total)
		if m.widgets.enabled {
			label = fmt.Sprintf(" %3d ", total)
		}
	}
	selector := m.rangeLabel()
	if w < len(bins)+l.Width(label)+l.Width(selector) {
		return ""
	}
	if m.curve {
		levels := m.activityLevels(bins, peak)
		var chart string
		if m.widgets.view == heatmapView {
			chart = m.heatmap(levels)
		} else {
			chart = m.activityCurve(levels)
		}
		return chart + paint(label, text, mantle, false) + selector
	}
	// One time bucket per cell. Connect adjacent heights using the
	// two dot columns so steep changes still read as a continuous line.
	dots := [2][4]rune{{0x40, 4, 2, 1}, {0x80, 32, 16, 8}}
	prev := 0
	var chart strings.Builder
	for i, n := range bins {
		level := (n*3 + peak - 1) / peak
		left := level
		if i > 0 {
			left = (prev + level + 1) / 2
		}
		glyph := string(rune(0x2800) | dots[0][left] | dots[1][level])
		tone := activityTones[i]
		if n == 0 && prev == 0 {
			tone = edge
		}
		if i == len(bins)-1 {
			tone = "#a7f3ff"
		}
		chart.WriteString(paint(glyph, tone, mantle, i == len(bins)-1))
		prev = level
	}
	return chart.String() + paint(label, muted, mantle, false) + selector
}

func (m *model) groupSections() {
	m.totals = [sectionCount]int{}
	visible := m.list[:0]
	for _, r := range m.list {
		section := r.section
		m.totals[section]++
		if m.folded[section] && m.cur().input.Value() == "" {
			if m.totals[section] > 1 {
				continue
			}
			r = row{section: section, folded: true, key: fmt.Sprintf("fold:%d", section)}
		}
		visible = append(visible, r)
	}
	m.list = visible
}

func (m *model) toggleSection(index int, collapse bool) {
	if m.cur().input.Value() != "" {
		return
	}
	section := m.list[index].section
	m.folded[section] = collapse
	for index > 0 && m.list[index-1].section == section {
		index--
	}
	m.cur().key = ""
	m.cur().index = index
	m.rebuild()
}

func (m *model) jumpSection(section overviewSection) {
	m.folded[section] = false
	m.views[overview].input.Reset()
	m.changeView(overview)
	for i, r := range m.list {
		if r.section == section && (section != completed || r.state == "done") {
			m.move(i)
			return
		}
	}
	if section == inProgress && m.totals[pinnedAgents] > 0 {
		m.folded[pinnedAgents] = false
		m.rebuild()
		for i, r := range m.list {
			if r.section == pinnedAgents && r.status() == "Working" {
				m.move(i)
				return
			}
		}
	}
	m.notice = "No items in " + m.sectionName(section)
	m.expires = time.Now().Add(2 * time.Second)
}
