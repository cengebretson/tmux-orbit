package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"time"
)

// Only the optional worker backs off. The UI and removal paths never
// consult this state, and restarting the worker always runs a cold pass.
type workerSchedule struct {
	last            time.Time
	inputs, results [32]byte
	idle            int
}

func workerInterval(configured time.Duration, idle int) time.Duration {
	base := max(configured, 2*time.Minute)
	return min(base*(1<<idle), max(base, 8*time.Minute))
}

func (s workerSchedule) due(now time.Time, interval time.Duration, inputs [32]byte) bool {
	idle := s.idle
	if inputs != s.inputs {
		idle = 0
	}
	return s.last.IsZero() || !now.Before(s.last.Add(workerInterval(interval, idle)))
}

func (s *workerSchedule) record(now time.Time, inputs, results [32]byte, success bool) {
	if !success {
		*s = workerSchedule{last: now}
		return
	}
	idle := 0
	if !s.last.IsZero() && inputs == s.inputs && results == s.results {
		idle = min(2, s.idle+1)
	}
	*s = workerSchedule{last: now, inputs: inputs, results: results, idle: idle}
}

// Watch workspace changes without running Git or contacting GitHub. Ignore
// tmux focus changes unless the user opted into current-pane scope.
func workerInputs(c pullConfig, panes string) [32]byte {
	if c.scope != "current" {
		c.origin = ""
	}
	return sha256.Sum256([]byte(fmt.Sprintf("%#v\x00%s", c, panes)))
}

// Probe only during an extended idle interval. These are the same
// metadata checks used for file reuse, without spawning Git.
func (m *model) checkoutChanged() bool {
	for _, t := range m.trees.items {
		cached, ok := m.trees.worker.rows[t.path]
		if !ok || t.blocked == activePRFiles {
			continue
		}
		stamp, ok := inspectionStamp(t.path, cached.dir)
		if !ok || stamp != cached.stamp {
			return true
		}
	}
	return false
}

// Compare stable facts rather than fetch times, cache ages or display order.
func (m *model) workerResults() [32]byte {
	rows := make([]string, 0, len(m.pr.items)+len(m.trees.items)+len(m.trees.branches))
	for _, p := range m.pr.items {
		rows = append(rows, fmt.Sprintf("pr %q %d %t %d %q %q %q %t %v %d %d",
			p.Repository, p.Number, p.ForReview, p.UpdatedAt.UnixNano(), p.HeadOID,
			p.ReviewDecision, p.MergeStateStatus, p.IsDraft, p.Checks,
			p.CopilotUnresolved, p.ReviewerThreads))
	}
	for _, list := range [][]worktree{m.trees.items, m.trees.branches} {
		for _, t := range list {
			// Open PRs stay protected regardless of transient processes or
			// whether a file check finished before GitHub confirmed the head.
			if t.open != 0 {
				rows = append(rows, fmt.Sprintf("open %s %d %q %t", hintID(t), t.open, t.remoteHead, t.verified))
				continue
			}
			rows = append(rows, fmt.Sprintf("git %s %q %q %q %q %d %t %t %t",
				hintID(t), t.remoteHead, t.blocked, t.ignored, t.activity,
				t.merged, t.dirty, t.verified, t.eligible()))
		}
	}
	slices.Sort(rows)
	h := sha256.New()
	for _, row := range rows {
		fmt.Fprintln(h, row)
	}
	return [32]byte(h.Sum(nil))
}
