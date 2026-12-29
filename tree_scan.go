package main

import (
	"context"
	"fmt"
	"slices"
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

func startTreeScan(u treeUpdate, github bool, client func() graphQuery, inspect func(*worktree, context.Context)) treeUpdate {
	items, branches := slices.Clone(u.items), slices.Clone(u.branches)
	for i := range u.items {
		if u.items[i].blocked == "" {
			u.items[i].blocked = "Checking…"
		}
	}
	pending := 0
	for i := range u.branches {
		if github && u.branches[i].needsVerification() {
			u.branches[i].pendingCheck = "GitHub…"
			pending++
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
			go func() {
				if pending == 0 {
					remote <- true
					return
				}
				do := client()
				verifyBranches(ctx, branches, do, func(i int, b worktree) { results <- scanResult{index: i, item: b} })
				remote <- do != nil
			}()
			var activity activityScan
			if len(items) > 0 {
				activity = localActivity(ctx)
			}
			parallel(len(items), func(i int) {
				inspect(&items[i], ctx)
				if items[i].root != "" {
					items[i].runtimeInfo = activity.check(ctx, items[i].path)
				}
				if github && items[i].inspected && paneInUse(ctx, items[i].path) {
					items[i].inspected = false
					items[i].blocked = "In use or unavailable"
					items[i].ignoredOK = false
				}
				results <- scanResult{index: i, item: items[i]}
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
					snapshot := treeUpdate{items: slices.Clone(state.items), branches: slices.Clone(state.branches), warning: state.warning, next: next}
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
