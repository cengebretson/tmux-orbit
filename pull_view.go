package main

import (
	"context"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var pullGroups = [...]struct{ name, color string }{
	{"Needs attention", peach}, {"Awaiting review", lavender}, {"Approved", green}, {"Drafts", muted}, {"Your review", sapphire},
}

func (p pullRequest) group() overviewSection {
	switch {
	case p.ForReview:
		return 4
	case p.IsDraft:
		return 3
	case p.HasMergeConflicts || p.Checks.needsAttention() || p.CopilotUnresolved+p.ReviewerThreads > 0 || p.ReviewDecision == "CHANGES_REQUESTED":
		return 0
	case p.ReviewDecision == "APPROVED":
		return 2
	default:
		return 1
	}
}

func (p pullRequest) status() (string, string) {
	switch {
	case p.HasMergeConflicts:
		return "Conflict", red
	case p.Checks.Failed > 0:
		return fmt.Sprintf("%d failed", p.Checks.Failed), red
	case p.ReviewDecision == "CHANGES_REQUESTED":
		return "Changes", peach
	case p.ReviewerThreads+p.CopilotUnresolved > 0:
		return quantity(p.ReviewerThreads+p.CopilotUnresolved, "thread"), peach
	case p.Checks.ActionRequired > 0:
		return "Action needed", peach
	case p.Checks.Cancelled > 0:
		return fmt.Sprintf("%d cancelled", p.Checks.Cancelled), peach
	case p.Checks.Stale > 0:
		return fmt.Sprintf("%d stale", p.Checks.Stale), peach
	case p.Incomplete:
		return "Partial", peach
	case p.Checks.Pending > 0:
		return fmt.Sprintf("%d pending", p.Checks.Pending), sapphire
	case p.Checks.Passed > 0:
		return "CI passed", green
	case p.Checks.Neutral > 0:
		return "Neutral", muted
	case p.Checks.Skipped > 0:
		return "Skipped", muted
	default:
		return "No checks", muted
	}
}

func (p pullRequest) matches(q string) bool {
	fields := strings.ToLower(strings.Join([]string{p.Author, p.Change, p.Repository, p.Title, p.Branch, fmt.Sprintf("#%d", p.Number), p.Jira.Key, p.Jira.Status, strings.Join(p.Labels, " "), strings.Join(p.RequestedReviewers, " "), strings.ReplaceAll(p.ReviewDecision, "_", " ")}, " "))
	flags := map[string]bool{"#reviews": p.ForReview, "#mine": !p.ForReview, "#changed": p.Change != "", "#draft": p.IsDraft, "#conflict": p.HasMergeConflicts, "#failing": p.Checks.Failed > 0, "#cancelled": p.Checks.Cancelled > 0, "#pending": p.Checks.Pending > 0, "#approved": p.ReviewDecision == "APPROVED", "#attention": p.group() == 0, "#waiting": p.group() == 1, "#threads": p.ReviewerThreads+p.CopilotUnresolved > 0}
	for _, word := range strings.Fields(strings.ToLower(q)) {
		term, exclude := strings.CutPrefix(word, "!")
		match, known := flags[term]
		if !known {
			match = strings.Contains(fields, term)
		}
		if match == exclude {
			return false
		}
	}
	return true
}

func (m *model) pullRows(q string) []row {
	var rows []row
	byBranch := map[checkout]pane{}
	for _, p := range m.ps {
		co := m.pr.paths[p.directory()]
		if co.branch == "" {
			continue
		}
		prev := byBranch[co]
		if prev.id == "" || p.agentRank() > prev.agentRank() {
			byBranch[co] = p
		}
	}
	for i := range m.pr.items {
		p := &m.pr.items[i]
		if !p.matches(q) {
			continue
		}
		co := p.headCheckout()
		rows = append(rows, row{pr: p, kind: leaf, section: p.group(), key: fmt.Sprintf("%s#%d", p.Repository, p.Number), pane: byBranch[co]})
	}
	slices.SortStableFunc(rows, func(a, b row) int {
		if a.section != b.section {
			return int(a.section) - int(b.section)
		}
		return b.pr.UpdatedAt.Compare(a.pr.UpdatedAt)
	})
	return rows
}

type pullColumns struct {
	number, ticket, repo, status, age int
	shared                            string
	counts                            [len(treeGroups)]int
	names                             map[string]string
}

func (m *model) pullAge(p *pullRequest) string {
	if !p.UpdatedAt.IsZero() {
		return m.elapsed(p.UpdatedAt.Unix())
	}
	if p.IdleDays > 0 {
		return fmt.Sprintf("%dd", p.IdleDays)
	}
	return ""
}

// Measure the filtered list so scrolling across groups never shifts titles.
func (m *model) pullColumns(w int) pullColumns {
	c := pullColumns{names: make(map[string]string)}
	owners := map[string]string{}
	for i, r := range m.list {
		p := r.pr
		c.counts[r.section] += max(1, r.count)
		if r.folded {
			if i == 0 {
				c.shared = r.summary
			} else if c.shared != r.summary {
				c.shared = ""
			}
			continue
		}
		c.number = max(c.number, len(fmt.Sprintf("#%d", p.Number)))
		label, _ := p.status()
		c.status = max(c.status, len(label))
		c.age = max(c.age, len(m.pullAge(p)))
		c.ticket = max(c.ticket, l.Width(safe(p.Jira.Key)))
		if i == 0 {
			c.shared = p.Repository
		} else if c.shared != p.Repository {
			c.shared = ""
		}
		_, name, ok := strings.Cut(p.Repository, "/")
		if !ok {
			name = p.Repository
		}
		if prev, found := owners[name]; found && prev != p.Repository {
			c.names[prev] = safe(prev)
			c.names[p.Repository] = safe(p.Repository)
		} else {
			owners[name] = p.Repository
			c.names[p.Repository] = safe(name)
		}
	}
	if c.shared == "" && w >= 56 {
		for _, name := range c.names {
			c.repo = max(c.repo, min(l.Width(name), 18, w/5))
		}
	}
	budget := w - c.number - c.status - c.repo - 10
	if w < 56 || c.ticket > min(16, budget-19) {
		c.ticket = 0
	}
	if w < 78 || budget-c.ticket-c.age < 26 {
		c.age = 0
	}
	return c
}

func (m *model) pullHeading(i, w int, c pullColumns) string {
	section := m.list[i].section
	var g struct{ name, color string }
	if m.treeView() {
		g = treeGroups[section]
		if m.trees.unified {
			if section == readyGroup {
				g.name = "Ready"
			}
			if section == reviewGroup {
				g.name = "Agent review"
			}
		}
		if section == readyGroup && m.trees.branchMode {
			g.name = "Ready for cleanup"
		}
	} else {
		g = pullGroups[section]
	}
	if m.cur().input.Value() == "" {
		g.name = m.disclosure(m.list[i].folded) + " " + g.name
	}
	if m.list[i].folded && i == m.cur().index {
		g.name = "› " + g.name
	}
	title := paint("  "+g.name+" ", g.color, mantle, true) + m.pill(fmt.Sprint(c.counts[section]), g.color, surface, mantle)
	room := w - l.Width(title) - 3
	repo := ""
	if i == m.cur().top && c.shared != "" && room >= 14 {
		repo = paint(" "+ansi.Truncate(safe(c.shared), room-6, "…")+" ", muted, mantle, false)
	}
	if m.treeView() && m.trees.unified && section == readyGroup && m.cur().input.Value() == "" {
		s := m.trees.summary
		info := fmt.Sprintf(" %d trees · %d delete · %d archive ", s.removals, s.counts[readyGroup]-s.removals-s.archives, s.archives)
		if room >= l.Width(info) {
			repo = paint(info, muted, mantle, false)
		}
	}
	if m.treeView() && m.trees.branchMode && section == readyGroup && m.cur().input.Value() == "" && !m.trees.loading {
		s := m.trees.summary
		info := fmt.Sprintf(" #delete %d · #archive %d ", s.counts[readyGroup]-s.archives, s.archives)
		if room >= l.Width(info) {
			repo = paint(info, muted, mantle, false)
		}
	}
	if m.treeView() && (section == keepGroup || section == reviewGroup) && m.cur().input.Value() == "" && !m.trees.loading && !m.trees.branchMode {
		s := m.trees.summary
		info := fmt.Sprintf(" #dirty %d · other %d ", s.dirty, s.counts[keepGroup]-s.dirty)
		if section == reviewGroup {
			info = fmt.Sprintf(" #files %d · inspect ignored files ", s.files)
			if s.files == 0 {
				info = ""
			}
		}
		if info != "" && room >= l.Width(info) {
			repo = paint(info, muted, mantle, false)
		}
	}
	rule := strings.Repeat("─", max(0, room-l.Width(repo)))
	return fill(title+paint("  "+rule, edge, mantle, false)+repo, w, mantle)
}

func pullTitle(title, key string) string {
	if key == "" {
		return title
	}
	for _, prefix := range []string{key, "[" + key + "]"} {
		if len(title) <= len(prefix) || !strings.EqualFold(title[:len(prefix)], prefix) {
			continue
		}
		rest := title[len(prefix):]
		if strings.HasPrefix(rest, ":") || strings.HasPrefix(rest, " ") {
			if trimmed := strings.TrimSpace(strings.TrimPrefix(rest, ":")); trimmed != "" {
				return trimmed
			}
		}
	}
	return title
}

func (m *model) pullLine(r row, w int, on bool, c pullColumns) string {
	p := r.pr
	bg := mantle
	if m.hoverKey == r.key {
		bg = tint(blue)
	}
	if on {
		bg = surface
	}
	left := paint(" ", text, bg, false)
	if c.repo > 0 {
		left += paint(padded(c.names[p.Repository], c.repo)+"  ", muted, bg, false)
	}
	left += paint(padded(fmt.Sprintf("#%d", p.Number), c.number)+"  ", sapphire, bg, on)
	title := safe(p.Title)
	if c.ticket > 0 {
		key := safe(p.Jira.Key)
		left += paint(padded(key, c.ticket)+"  ", lavender, bg, false)
		title = pullTitle(title, key)
	}
	if p.Change != "" {
		left += paint("● ", lavender, bg, true)
	}
	left += paint(title, text, bg, on)
	label, color := p.status()
	label = strings.Repeat(" ", (c.status-len(label))/2) + label
	right := m.pill(padded(label, c.status), color, tint(color), bg) + paint(" ", text, bg, false)
	if c.age > 0 {
		right = paint(fmt.Sprintf("  %*s  ", c.age, m.pullAge(p)), muted, bg, false) + right
	} else {
		right = paint("  ", text, bg, false) + right
	}
	if w >= 73 && r.id != "" {
		right = paint("  "+m.icon("󰆍")+ansi.Truncate(safe(r.sname), min(12, w/10), "…"), muted, bg, false) + right
	}
	line := pair(left, right, w-2, bg)
	if on && !m.plain {
		_, cap := m.caps(bg, mantle)
		return paint("▎", sapphire, bg, false) + line + cap
	}
	if bg == mantle {
		space := paint(" ", text, bg, false)
		return space + line + space
	}
	return m.roundedRow(line, bg, mantle)
}

func (m *model) pullDetails(r row, w, h int) []string {
	p := r.pr
	d, ready := m.pr.detail.cache[detailKey(r)]
	var lines []string
	line := func(s string) { lines = append(lines, fill(paint("  ", text, mantle, false)+s, w, mantle)) }
	wrap := func(s, color string, bold bool) {
		for _, part := range strings.Split(ansi.Wrap(s, max(1, w-4), ""), "\n") {
			line(paint(part, color, mantle, bold))
		}
	}
	note := func(s string) { wrap(safe(s), muted, false) }
	heading := func(s string) { line(""); wrap(safe(s), accents[pulls], true) }
	expanded := m.saved != nil
	field := func(label, value, color string) {
		if value == "" {
			return
		}
		prefix := padded(label, 10)
		for _, part := range strings.Split(ansi.Wrap(safe(value), max(1, w-14), ""), "\n") {
			line(paint(prefix, muted, mantle, false) + paint(part, color, mantle, false))
			prefix = "          "
		}
	}
	title := safe(p.Title)
	if p.Jira.Key != "" {
		title = pullTitle(title, safe(p.Jira.Key))
	}
	wrap(title, text, true)
	if p.ForReview && p.Author != "" {
		field("Review", "Your review · PR by @"+p.Author, sapphire)
	}
	if p.Change != "" {
		field("Changed", p.Change, lavender)
	}
	var meta []string
	if p.IsDraft {
		meta = append(meta, "Draft")
	}
	if key := strings.TrimSpace(p.Jira.Key + " " + p.Jira.Status); key != "" {
		meta = append(meta, key)
	}
	if !d.when.IsZero() {
		meta = append(meta, m.elapsed(d.when.Unix())+" ago")
		if d.author != "" {
			meta = append(meta, d.author)
		}
	} else if age := m.pullAge(p); age != "" {
		meta = append(meta, "Updated "+age+" ago")
	}
	if len(meta) > 0 {
		note(strings.Join(meta, "  ·  "))
	}
	badges := ""
	for _, label := range p.Labels {
		fg, shade := p.labelTone(label)
		chip := m.pill(ansi.Truncate(safe(label), max(1, w-6), "…"), fg, shade, mantle)
		if badges != "" && l.Width(badges+chip) > w-4 {
			line(badges)
			badges = ""
		}
		badges += chip + paint(" ", text, mantle, false)
	}
	if badges != "" {
		line(badges)
	}
	line("")
	review := strings.ToLower(strings.ReplaceAll(first(p.ReviewDecision, "no decision"), "_", " "))
	merge := strings.ToLower(strings.ReplaceAll(first(p.MergeStateStatus, "unknown"), "_", " "))
	if p.HasMergeConflicts {
		merge = "conflict"
	}
	field("Review", strings.TrimPrefix(review, "review ")+"  ·  merge "+merge, text)
	checks, checkColor := p.checksLabel()
	field("CI", checks, checkColor)
	if p.Checks.Superseded > 0 {
		note(fmt.Sprintf("%d cancelled · replaced by later successful runs", p.Checks.Superseded))
		if p.Checks.Rollup != "" {
			field("GitHub", strings.ToLower(p.Checks.Rollup), muted)
		}
	}
	if p.Incomplete {
		wrap("Partial counts · verify on GitHub", peach, true)
	}
	if p.ReviewerThreads+p.CopilotUnresolved > 0 || expanded {
		field("Threads", fmt.Sprintf("%d reviewer · %d Copilot", p.ReviewerThreads, p.CopilotUnresolved), text)
	}
	if len(p.RequestedReviewers) > 0 {
		field("Requested", strings.Join(p.RequestedReviewers, ", "), text)
	}
	if d.worktree != "" || r.id != "" {
		heading("LOCAL WORKSPACE")
	} else {
		line("")
	}
	if r.id != "" {
		field("Pane", m.previewLocation(r.pane, 0), sapphire)
		field("Agent", m.agentLabel(r.pane), lavender)
		if expanded {
			field("Task", r.task, text)
		}
	}
	branch := safe(p.Branch)
	if !expanded {
		branch = ansi.Truncate(branch, max(1, w-14), "…")
	}
	field("Branch", branch, lavender)
	if d.divergence {
		field("Base", strings.TrimSpace(fmt.Sprintf("%s  ↑%d ahead  ↓%d behind", p.Base, d.ahead, d.behind)), sapphire)
	}
	if d.worktree != "" {
		path := d.worktree
		if !expanded {
			path = safe(filepath.Base(path))
		}
		if d.state != "" {
			path = d.state + " · " + path
		}
		if !expanded {
			path = ansi.Truncate(path, max(1, w-14), "…")
		}
		field("Worktree", path, peach)
	}
	if expanded {
		field("PR URL", p.URL, muted)
		field("Jira URL", p.Jira.URL, muted)
	}
	if !ready {
		line("")
		note("Loading changes…")
	} else if !d.unavailable {
		heading("COMMITS AHEAD OF " + p.Base)
		for _, c := range d.commits {
			hash := paint(safe(c.Hash)+"  ", peach, mantle, false)
			subject := safe(c.Subject)
			if !expanded {
				subject = pullTitle(subject, safe(p.Jira.Key))
			}
			for i, part := range strings.Split(ansi.Wrap(subject, max(1, w-l.Width(hash)-4), ""), "\n") {
				if i == 1 {
					hash = paint(strings.Repeat(" ", l.Width(hash)), text, mantle, false)
				}
				line(hash + paint(part, text, mantle, false))
			}
		}
		if d.ahead == 0 {
			note("(none)")
		} else if n := d.ahead - len(d.commits); n > 0 {
			note(fmt.Sprintf("… %d more", n))
		}
		heading("CHANGED FILES")
		for _, file := range d.files {
			name := safe(file)
			if !expanded && l.Width(name) > w-4 {
				name = ansi.TruncateLeft(name, l.Width(name)-(w-5), "…")
			}
			wrap(name, text, false)
		}
		if d.totalFiles == 0 {
			note("(none)")
		} else if n := d.totalFiles - len(d.files); n > 0 {
			note(fmt.Sprintf("… %d more", n))
		}
	} else if p.NodeID != "" {
		line("")
		note("Changes unavailable · F8 to retry")
	}
	for len(lines) < h {
		line("")
	}
	return lines
}

func (m *model) pullStatus() string {
	s := m.pr.scope
	if !m.pr.stamp.IsZero() {
		s += " · " + m.pr.stamp.Local().Format("15:04")
	}
	if m.pr.loading {
		return s + " · Loading…"
	}
	if m.pr.warning != "" {
		return m.pr.warning + " · " + s
	}
	return s
}

func (m *model) pullChoices() []choice {
	opts := []choice{{"pr-refresh", "Refresh pull requests"}}
	if r := m.selected(); r.pr != nil {
		if r.id != "" {
			label := "Jump to " + r.location()
			if r.agentRank() > 0 {
				label = "Jump to agent · " + r.location()
			}
			opts = append(opts, choice{"enter", label})
		}
		if m.pr.detail.cache[detailKey(r)].linked {
			opts = append(opts, choice{"pr-reveal", "Reveal worktree"})
		}
		opts = append(opts, choice{"pr-open", "Open pull request"}, choice{"pr-copy", "Copy pull request URL"}, choice{"pr-report", "Copy short report"})
		if r.pr.Jira.URL != "" {
			opts = append(opts, choice{"pr-issue", "Open Jira issue (F9)"})
		}
	}
	return opts
}

type pullJump struct {
	key, target string
	valid       bool
}

func (m *model) pullAction(key string) tea.Cmd {
	if key == "pr-refresh" {
		if !m.pr.loading {
			m.stopPullDetail()
			m.pr.detail.cache = nil
		}
		return m.requestPulls(true)
	}
	r := m.selected()
	if m.tab != pulls && r.pr == nil {
		r.pr = m.panePull(r)
	}
	if r.pr == nil {
		m.notice = "Project changed · reopen actions"
		return nil
	}
	if key == "pr-reveal" {
		if m.selected().pr != nil {
			d := m.pr.detail.cache[detailKey(r)]
			if d.linked {
				return m.revealTree(d.worktree)
			}
		} else if m.repo.dir == r.previewSource(m.ps).directory() && m.repo.linked {
			return m.revealTree(m.repo.path)
		}
		m.notice = "Worktree unavailable"
		return nil
	}
	if key == "enter" && r.id != "" {
		if m.err != nil {
			return nil
		}
		// Branches can change while the PR cache is fresh. Revalidate the
		// destination without blocking the UI or following a changed selection.
		target, dir, key := r.destination(), r.directory(), r.key
		expected := m.pr.paths[dir]
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			return pullJump{key, target, localCheckout(ctx, dir) == expected}
		}
	}
	link := r.pr.URL
	if key == "pr-issue" {
		link = r.pr.Jira.URL
		if link == "" {
			m.notice = "No Jira link · check ORBIT_JIRA_URL_TEMPLATE and ticket key"
			return nil
		}
	}
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || safe(link) != link {
		m.notice = "Invalid HTTPS link"
		return nil
	}
	if key == "pr-report" || key == "pr-copy" {
		value := link
		if key == "pr-report" {
			lines := []string{}
			for _, item := range m.pullRows(m.cur().input.Value()) {
				p := item.pr
				if p == nil {
					continue
				}
				status, _ := p.status()
				lines = append(lines, safe(fmt.Sprintf("%s  %s  ·  %s  ·  %s  %s", item.key, p.Title, status, first(p.ReviewDecision, "No review"), p.URL)))
			}
			value = strings.Join(lines, "\n")
		}
		return func() tea.Msg {
			if copyBuffer(value) != nil {
				return copyResult("Copy failed")
			}
			return copyResult("Copied to tmux buffer")
		}
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		opener := "xdg-open"
		if runtime.GOOS == "darwin" {
			opener = "open"
		}
		if exec.CommandContext(ctx, opener, link).Run() != nil {
			return copyResult("Could not open link")
		}
		return copyResult("Opened in browser")
	}
}
