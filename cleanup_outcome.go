package main

import "fmt"

// The action and the effects are distinct. A checkout can be gone even
// when its branch had to be kept after a second safety check.
type cleanupState uint8

const (
	skippedAction cleanupState = iota
	failedAction
	completedAction
	partialAction
)

type cleanupOutcome struct {
	state                                      cleanupState
	message                                    string
	treeRemoved, branchDeleted, branchArchived bool
}

func skippedCleanup(msg string) cleanupOutcome {
	return cleanupOutcome{state: skippedAction, message: msg}
}
func failedCleanup(msg string) cleanupOutcome {
	return cleanupOutcome{state: failedAction, message: msg}
}
func completedCleanup(msg string) cleanupOutcome {
	return cleanupOutcome{state: completedAction, message: msg}
}

func (o cleanupOutcome) afterRemoval() cleanupOutcome {
	o.treeRemoved = true
	switch {
	case o.branchDeleted:
		o.message = "Removed worktree and local branch"
	case o.branchArchived:
		o.message = "Removed worktree · " + o.message
	default:
		o.state = partialAction
		o.message = "Removed worktree · kept branch · " + o.message
	}
	return o
}

func (b *bulkRun) record(t worktree, o cleanupOutcome) {
	b.outcome = o
	state := [...]string{"Skipped", "Failed", "Done", "Partial"}[o.state]
	b.receipt += fmt.Sprintf("%s  ·  %s\n%s\n%s\n\n", state, safe(first(t.branch, t.path)), safe(first(t.path, t.root)), safe(o.message))
	if o.treeRemoved {
		b.treesDone++
	}
	if o.branchDeleted {
		b.branchesDone++
	}
	if o.branchArchived {
		b.archived++
	}
	switch o.state {
	case completedAction:
		b.completed++
	case failedAction:
		b.failed++
	case partialAction:
		b.partial++
	}
	b.next++
}

func (b bulkRun) skipped() int { return b.next - b.completed - b.failed - b.partial }

func (b bulkRun) counts() string {
	s := fmt.Sprintf("%d skipped · %d failed", b.skipped(), b.failed)
	if b.partial > 0 {
		s = fmt.Sprintf("%d partial · ", b.partial) + s
	}
	return s
}
