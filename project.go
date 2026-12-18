package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func (p *pullRequest) headCheckout() checkout {
	return checkout{strings.ToLower(first(p.HeadRepository, p.Repository)), p.Branch}
}

// Multiple PRs can share a head branch but target different base branches.
// Don't silently pick one for a pane or worktree.
func (m *model) checkoutPull(co checkout) *pullRequest {
	if co.repo == "" || co.branch == "" {
		return nil
	}
	var match *pullRequest
	for i := range m.pr.items {
		p := &m.pr.items[i]
		if p.headCheckout() != co {
			continue
		}
		if match != nil {
			return nil
		}
		match = p
	}
	return match
}

func (m *model) panePull(r row) *pullRequest {
	if r.overviewItem() {
		return nil
	}
	if m.tab == pulls || m.pr.provider == "" || r.key == "" || r.kind == session || m.tab == recent || m.tab == overview && r.section == away {
		return nil
	}
	dir := r.previewSource(m.ps).directory()
	if dir == "" {
		return nil
	}
	co := m.pr.paths[dir]
	if m.repo.dir == dir {
		co = checkout{m.repo.origin, m.repo.branch}
	}
	return m.checkoutPull(co)
}

func (p *pullRequest) checksLabel() (string, string) {
	c := p.Checks
	var checks []string
	if c.Passed > 0 {
		checks = append(checks, fmt.Sprintf("%d passed", c.Passed))
	}
	if c.Failed > 0 {
		checks = append(checks, fmt.Sprintf("%d failed", c.Failed))
	}
	if c.Cancelled > 0 {
		checks = append(checks, fmt.Sprintf("%d cancelled", c.Cancelled))
	}
	if c.ActionRequired > 0 {
		checks = append(checks, fmt.Sprintf("%d need action", c.ActionRequired))
	}
	if c.Stale > 0 {
		checks = append(checks, fmt.Sprintf("%d stale", c.Stale))
	}
	if c.Pending > 0 {
		checks = append(checks, fmt.Sprintf("%d pending", c.Pending))
	}
	if c.Skipped > 0 {
		checks = append(checks, fmt.Sprintf("%d skipped", c.Skipped))
	}
	if c.Neutral > 0 {
		checks = append(checks, fmt.Sprintf("%d neutral", c.Neutral))
	}
	color := text
	switch {
	case c.Failed > 0:
		color = red
	case c.needsAttention():
		color = peach
	case c.Pending > 0:
		color = sapphire
	case c.Passed > 0:
		color = green
	}

	return first(strings.Join(checks, " · "), "No checks"), color
}

func (m *model) projectLines(r row, p *pullRequest, w int) []string {
	var lines []string
	add := func(label, value, color string) {
		if value == "" {
			return
		}
		width := max(1, w-14)
		parts := []string{ansi.Truncate(safe(value), width, "…")}
		if m.saved != nil {
			parts = strings.Split(ansi.Wrap(safe(value), width, ""), "\n")
		}
		for _, part := range parts {
			lines = append(lines, fill(paint("  "+padded(label, 10), muted, mantle, false)+paint(part, color, mantle, false), w, mantle))
			label = ""
		}
	}
	source := r.previewSource(m.ps)
	if m.saved != nil {
		add("Jira", strings.TrimSpace(p.Jira.Key+"  "+p.Jira.Status), lavender)
	}
	add("Branch", p.Branch, lavender)
	review, color := "Awaiting review", lavender
	switch {
	case p.IsDraft:
		review, color = "Draft", muted
	case p.HasMergeConflicts:
		review, color = "Conflict", red
	case p.ReviewDecision == "CHANGES_REQUESTED":
		review, color = "Changes requested", peach
	case p.ReviewDecision == "APPROVED":
		review, color = "Approved", green
	}
	add("PR", fmt.Sprintf("#%d  %s", p.Number, review), color)
	checks, color := p.checksLabel()
	if p.Incomplete {
		checks = "Partial · " + checks
		color = peach
	}
	add("CI", checks, color)
	if m.repo.dir == source.directory() && m.repo.root != "" {
		label := m.repo.root
		if m.repo.state != "" {
			label = m.repo.state + " · " + label
		}
		add("Worktree", label, peach)
	}
	if m.saved != nil {
		add("Title", p.Title, text)
		add("Repository", p.Repository, muted)
		add("PR URL", p.URL, muted)
		add("Jira URL", p.Jira.URL, muted)
	}
	return lines
}

func (p pane) agentRank() int {
	if p.running {
		return 2
	}
	if p.claimed || p.agent == "Codex" || p.agent == "Claude" {
		return 1
	}
	return 0
}

func (m *model) agentLabel(p pane) string {
	if p.agentRank() == 0 {
		return ""
	}
	label := first(p.agent, "Agent") + " · " + p.status()
	if p.status() == "Working" && p.started > 0 {
		label += " · " + m.elapsed(p.started)
	}
	return label
}

func (m *model) projectActions(r row) []choice {
	p := m.panePull(r)
	if p == nil {
		return nil
	}
	opts := []choice{{"pr-open", fmt.Sprintf("Open PR #%d", p.Number)}}
	if p.Jira.URL != "" {
		opts = append(opts, choice{"pr-issue", "Open Jira issue " + safe(p.Jira.Key)})
	}
	if m.repo.dir == r.previewSource(m.ps).directory() && m.repo.linked {
		opts = append(opts, choice{"pr-reveal", "Reveal worktree"})
	}
	return opts
}

// Follow an explicit reveal even when the initial worktree scan is still running.
func (m *model) revealTree(path string) tea.Cmd {
	if path == "" {
		m.notice = "Worktree unavailable"
		return nil
	}
	m.trees.unified = false
	m.trees.active = true
	m.trees.branchMode = false
	m.trees.marks = nil
	m.trees.folded[0] = [len(treeGroups)]bool{}
	m.trees.reveal = path
	m.changeView(pulls)
	m.resolveReveal(false)
	if m.trees.reveal != "" {
		m.trees.next = time.Time{}
	}
	return m.resetPreview()
}

func (m *model) resolveReveal(final bool) {
	if !m.treeView() || m.trees.reveal == "" {
		return
	}
	for _, t := range m.trees.items {
		if t.path == m.trees.reveal {
			c := m.cur()
			c.key = "tree:" + t.path
			m.trees.reveal = ""
			m.rebuild()
			if m.selected().tree == nil || m.selected().tree.path != t.path {
				c.input.Reset()
				c.key = "tree:" + t.path
				m.rebuild()
			}
			return
		}
	}
	if final {
		m.trees.reveal = ""
		m.notice = "Worktree not found in current scope"
	}
}

func checkoutState(ctx context.Context, dir string) string {
	out, err := treeGit(ctx, dir, "status", "--porcelain=v1", "--untracked-files=normal", "--ignore-submodules=none")
	if err != nil {
		return ""
	}
	if out != "" {
		return "Local changes"
	}
	return "Clean"
}
