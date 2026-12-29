package main

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Workers publish values. Only the next Bubble Tea command mutates the
// accumulator, and rendered rows always point at independent snapshots.
type scanResult struct {
	index   int
	item    worktree
	warning string
}

const activePRFiles = "Open PR · F8 to inspect files"

type scanPlan struct {
	full     bool
	priority map[string]int
	old      map[string]string
	open     map[checkout]bool
	matches  map[mergePair]bool
}

func (m *model) scanPlan(full bool) scanPlan {
	p := scanPlan{
		full: full, priority: map[string]int{}, old: map[string]string{},
		open: map[checkout]bool{}, matches: map[mergePair]bool{},
	}
	// A stale PR list can only move a checkout later in the queue.
	for _, t := range m.trees.items {
		p.old[t.path] = t.head
		if t.open != 0 {
			p.open[checkout{t.repo, t.branch}] = true
		}
	}
	for _, pr := range m.pr.items {
		p.open[pr.headCheckout()] = true
	}
	if m.treeView() {
		for _, s := range m.slots() {
			if t := m.list[s.index].tree; t != nil {
				p.priority[first(t.path, t.checkedPath)] = -2
			}
		}
		if t := m.selected().tree; t != nil {
			p.priority[first(t.path, t.checkedPath)] = -3
		}
	}
	if !full {
		for _, t := range m.trees.branches {
			if t.matchedChanges {
				p.matches[t.mergePair()] = true
			}
		}
	}
	return p
}

func (p scanPlan) order(u treeUpdate) {
	for _, t := range u.items {
		if p.priority[t.path] < 0 {
			continue
		}
		if p.open[checkout{t.repo, t.branch}] {
			p.priority[t.path] = 2
		} else if p.old[t.path] != t.head {
			p.priority[t.path] = -1
		}
	}
	slices.SortStableFunc(u.items, func(a, b worktree) int { return p.priority[a.path] - p.priority[b.path] })
	slices.SortStableFunc(u.branches, func(a, b worktree) int { return min(0, p.priority[a.checkedPath]) - min(0, p.priority[b.checkedPath]) })
}

// The open PR index can finish while file workers are already running.
// Only an exact, freshly verified checkout may skip file inspection.
type activeCheckout struct{ root, path, branch, head string }

func (p scanPlan) activeCheckout(b worktree) (activeCheckout, bool) {
	if p.full || !b.verified || b.open <= 0 || b.prMatch != "Exact head" || b.prTip != b.head || b.checkedPath == "" {
		return activeCheckout{}, false
	}
	return activeCheckout{b.root, b.checkedPath, b.branch, b.head}, true
}

func (p scanPlan) start(u treeUpdate, github bool, client func() graphQuery, inspect func(*worktree, context.Context)) treeUpdate {
	items, branches := slices.Clone(u.items), slices.Clone(u.branches)
	for i := range u.items {
		if u.items[i].blocked == "" {
			u.items[i].blocked = "Checking…"
		}
	}
	waiting := map[activeCheckout]chan struct{}{}
	pending := 0
	for i := range u.branches {
		if github && u.branches[i].needsVerification() {
			u.branches[i].pendingCheck = "GitHub…"
			pending++
			b := u.branches[i]
			if !p.full && b.checkedPath != "" && p.open[checkout{b.repo, b.branch}] {
				waiting[activeCheckout{b.root, b.checkedPath, b.branch, b.head}] = make(chan struct{}, 1)
			}
		}
	}
	u.scanStatus = "Checking files and branches…"
	u.next = func() tea.Msg {
		// One local result, at most two per branch (GitHub and ancestry),
		// and one final status. Workers can finish even if the popup closes.
		results := make(chan scanResult, len(items)+2*pending+1)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			defer close(results)
			remote := make(chan bool, 1)
			var active sync.Map
			grace, stop := context.WithTimeout(ctx, 8*time.Second)
			defer stop()
			go func() {
				if pending == 0 {
					remote <- true
					return
				}
				do := client()
				p.verifyBranches(ctx, branches, do, func(i int, b worktree) {
					results <- scanResult{index: i, item: b}
					if key, ok := p.activeCheckout(b); ok {
						active.Store(key, true)
					}
					if ready := waiting[activeCheckout{b.root, b.checkedPath, b.branch, b.head}]; ready != nil {
						select {
						case ready <- struct{}{}:
						default:
						}
					}
				})
				remote <- do != nil
			}()
			// Capture process paths before spawning Git inside any checkout.
			// Otherwise lsof can report our own status commands as active users.
			var processes activityScan
			activity := sync.OnceValue(func() activityScan { return processes.withContainers(ctx) })
			panes := sync.OnceValue(func() panePaths { return readPanePaths(ctx) })
			if len(items) > 0 && items[0].root != "" {
				processes = processActivity(ctx)
				go activity()
			}
			// Keep local workers available for unrelated trees while likely PRs
			// wait for their own batch. All waits share one scan-wide deadline.
			var immediate, deferred []int
			for i, t := range items {
				if waiting[activeCheckout{t.root, t.path, t.branch, t.head}] != nil && t.blocked == "" {
					deferred = append(deferred, i)
				} else {
					immediate = append(immediate, i)
				}
			}
			jobs := append(immediate, deferred...)
			parallel(len(jobs), func(j int) {
				i := jobs[j]
				t := &items[i]
				key := activeCheckout{t.root, t.path, t.branch, t.head}
				if ready := waiting[key]; ready != nil && t.blocked == "" {
					select {
					case <-ready:
					case <-grace.Done():
					}
				}
				_, skip := active.Load(key)
				if skip && t.blocked == "" {
					t.blocked = activePRFiles
				} else {
					inspect(t, ctx)
				}
				if t.root != "" {
					t.runtimeInfo = activity().check(ctx, t.path)
				}
				if github && t.inspected && panes().inUse(t.path) {
					t.inspected = false
					t.blocked = "In use or unavailable"
					t.ignoredOK = false
				}
				results <- scanResult{index: i, item: *t}
			})
			warning := u.warning
			if !<-remote {
				warning = "GitHub unavailable"
			}
			if ctx.Err() != nil {
				warning = "Scan timed out"
			}
			results <- scanResult{index: -1, warning: warning}
		}()
		state := treeUpdate{items: slices.Clone(u.items), branches: slices.Clone(u.branches), warning: u.warning}
		files, checked := 0, 0
		var next tea.Cmd
		next = func() tea.Msg {
			// Coalesce bursts without polling while Git or GitHub is busy.
			result := <-results
			timer := time.NewTimer(120 * time.Millisecond)
			defer timer.Stop()
			for {
				if result.index < 0 {
					state.warning = result.warning
					attachBranches(state.items, state.branches)
					return state
				}
				if result.item.branchOnly {
					state.branches[result.index] = result.item
					if result.item.pendingCheck == "" {
						checked++
					}
				} else {
					state.items[result.index] = result.item
					files++
				}
				select {
				case result = <-results:
				case <-timer.C:
					snapshot := treeUpdate{hints: u.hints, items: slices.Clone(state.items), branches: slices.Clone(state.branches), warning: state.warning, next: next}
					attachBranches(snapshot.items, snapshot.branches)
					snapshot.scanStatus = fmt.Sprintf("Files %d/%d", files, len(items))
					if pending > 0 {
						snapshot.scanStatus += fmt.Sprintf(" · Branches %d/%d", checked, pending)
					}
					return snapshot
				}
			}
		}
		return next()
	}
	return u
}
