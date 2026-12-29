package main

import (
	"fmt"
	"net/url"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// GitHub still enforces current merge rules. Orbit only opens the PR.
func (p pullRequest) readyForMerge() bool {
	c := p.Checks
	return !p.refreshPending && !p.IsDraft && !p.ForReview && !p.Incomplete && !p.HasMergeConflicts &&
		p.ReviewDecision == "APPROVED" && p.MergeStateStatus == "CLEAN" &&
		p.ReviewerThreads == 0 && p.CopilotUnresolved == 0 && !c.Partial &&
		c.Passed > 0 && c.Pending == 0 && !c.needsAttention() && c.Rollup == "SUCCESS"
}

// Order by the reader's role. Keep secondary blockers reachable in Ctrl-K.
func (p pullRequest) nextActions() []choice {
	var actions []choice
	if p.ForReview {
		actions = append(actions, choice{"pr-files", "Review changed files"})
	}
	if p.HasMergeConflicts {
		actions = append(actions, choice{"pr-conflict", "Inspect merge conflicts"})
	}
	if p.Checks.needsAttention() {
		actions = append(actions, choice{"pr-checks", "Inspect CI checks"})
	}
	if p.ReviewerThreads+p.CopilotUnresolved > 0 {
		actions = append(actions, choice{"pr-thread", "Open unresolved discussion"})
	}
	if !p.ForReview && p.ReviewDecision == "CHANGES_REQUESTED" {
		actions = append(actions, choice{"pr-feedback", "Review requested changes"})
	}
	if p.readyForMerge() {
		actions = append(actions, choice{"pr-ready", "Review merge on GitHub"})
	}
	return actions
}

// Derive destinations from the selected PR only. Never follow comment text
// or an arbitrary URL supplied in review metadata.
func (p pullRequest) actionURL(key string) string {
	for _, action := range p.nextActions() {
		if action.key != key {
			continue
		}
		if key == "pr-ready" || key == "pr-feedback" {
			return p.URL
		}
		u, err := url.Parse(p.URL)
		if err != nil || u.Scheme != "https" || u.User != nil || !strings.EqualFold(u.Host, "github.com") || !strings.EqualFold(u.Path, fmt.Sprintf("/%s/pull/%d", p.Repository, p.Number)) {
			return p.URL
		}
		u.RawQuery, u.Fragment = "", ""
		switch key {
		case "pr-files":
			u.Path += "/files"
		case "pr-checks":
			u.Path += "/checks"
		case "pr-conflict":
			u.Path += "/conflicts"
		case "pr-thread":
			if ids.MatchString(p.DiscussionID) {
				u.Fragment = "discussion_r" + p.DiscussionID
			} else {
				u.Path += "/files"
			}
		}
		return u.String()
	}
	return ""
}

func (m *model) nextPullAction() tea.Cmd {
	if p := m.selected().pr; p != nil {
		if actions := p.nextActions(); len(actions) > 0 {
			return m.pullAction(actions[0].key)
		}
	}
	m.notice = "No pending PR action"
	return nil
}
