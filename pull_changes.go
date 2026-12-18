package main

import (
	"strings"
	"time"
)

// Compare only complete snapshots from the same repository and query cache.
// Keep the last signal through quiet refreshes so another open popup cannot
// erase a change before the user visits Overview.
func recordChanges(items, previous []pullRequest, now time.Time) {
	type key struct {
		repo   string
		number int
	}
	old := map[key]pullRequest{}
	for _, p := range previous {
		old[key{p.Repository, p.Number}] = p
	}
	for i := range items {
		p := &items[i]
		before, found := old[key{p.Repository, p.Number}]
		if !found || p.Incomplete || p.Checks.Partial || before.Incomplete || before.Checks.Partial {
			continue
		}
		var changes []string
		if p.ReviewDecision != before.ReviewDecision {
			switch p.ReviewDecision {
			case "APPROVED":
				changes = append(changes, "Approved")
			case "CHANGES_REQUESTED":
				changes = append(changes, "Changes requested")
			case "REVIEW_REQUIRED":
				changes = append(changes, "Review required")
			}
		}
		if p.Checks.Failed > before.Checks.Failed {
			changes = append(changes, "CI failed")
		} else if before.Checks.Failed > 0 && p.Checks.Failed == 0 && p.Checks.Passed > 0 && p.Checks.Pending == 0 && !p.Checks.needsAttention() {
			changes = append(changes, "CI passed")
		}
		if p.CommentCount != nil && before.CommentCount != nil && *p.CommentCount > *before.CommentCount {
			changes = append(changes, quantity(*p.CommentCount-*before.CommentCount, "new comment"))
		}
		threads := p.ReviewerThreads + p.CopilotUnresolved
		delta := threads - before.ReviewerThreads - before.CopilotUnresolved
		if delta < 0 {
			changes = append(changes, quantity(-delta, "fewer open thread"))
		}
		if delta > 0 {
			changes = append(changes, quantity(delta, "new thread"))
		}
		if len(changes) > 0 {
			p.Change = strings.Join(changes, " · ")
			p.ChangedAt = now.Unix()
		} else if before.ChangedAt > now.Add(-24*time.Hour).Unix() {
			p.Change, p.ChangedAt = before.Change, before.ChangedAt
		}
	}
}
