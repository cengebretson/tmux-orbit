package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func (t worktree) bundleOK() bool {
	return t.eligible() && !t.retainLocal() && (!t.localOnly || t.matchedChanges) && (t.integrated || t.matchedChanges)
}

// Pin the checked-out HEAD history before Git removes the worktree log.
// A failed second phase always leaves the local branch in place.
func (b *bulkRun) execute(ctx context.Context, t worktree, inUse func(context.Context, string) bool) cleanupOutcome {
	switch b.extra {
	case "tree-local-archive":
		return archiveUnpublished(ctx, t, b.do)
	case "tree-stop":
		return t.stopStack(ctx)
	case "restore":
		return b.restore.restore(ctx)
	}
	if b.bundle && !t.bundleOK() {
		return skippedCleanup("Cleanup blocked · not eligible for archive")
	}
	if b.extra == "tree-backup" || b.bundle && !t.branchOnly {
		trees, err := linkedTrees(ctx, t.root)
		if err != nil {
			return skippedCleanup("Backup blocked · missing repository")
		}
		ok := false
		for _, item := range trees {
			if item.path == t.path && item.head == t.head && item.branch == t.branch && item.blocked == "" {
				ok = true
			}
		}
		if !ok {
			return skippedCleanup("Backup blocked · checkout changed")
		}
		if b.bundle {
			if inUse(ctx, t.path) {
				return skippedCleanup("Cleanup blocked · checkout in use")
			}
			if v, err := treeGit(ctx, t.root, "for-each-ref", "--format=%(refname)", t.archiveRef()); err != nil || v != "" {
				return skippedCleanup("Cleanup blocked · check archive destination")
			}
		}
		v, err := t.snapshot(ctx)
		if err != nil {
			return failedCleanup("Git cleanup cancelled · file backup failed")
		}
		b.links = append(b.links, recoveryKeyFor(v))
		b.bytes += v.bytes
		b.backups++
		b.receipt += fmt.Sprintf("Files  %s  ·  %s\n", safe(v.file), diskLabel((v.bytes+1023)/1024))
		if !b.bundle {
			return completedCleanup("Saved files · " + diskLabel((v.bytes+1023)/1024))
		}
		pins, err := logPins(ctx, t, t.path, "HEAD")
		if err != nil {
			return skippedCleanup("Cleanup blocked · checkout log unavailable")
		}
		if pins != "" {
			if _, err = treeGitInput(ctx, t.root, "start\n"+pins+"prepare\ncommit\n", "update-ref", "--stdin"); err != nil {
				return failedCleanup("Git refused checkout log backup")
			}
		}
	}
	short, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if !b.bundle {
		return cleanTree(short, t, b.deleteBranch, b.do, inUse)
	}
	if !t.branchOnly {
		outcome := cleanTree(short, t, false, b.do, inUse)
		if !outcome.treeRemoved {
			return outcome
		}
	}
	outcome := finishBranch(short, t, b.do, true)
	if t.branchOnly {
		return outcome
	}
	return outcome.afterRemoval()
}

// Re-query after worktree removal. A fresh PR, checkout or changed tip
// must leave the local branch intact even if removal already succeeded.
func finishBranch(ctx context.Context, t worktree, do graphQuery, archive bool) cleanupOutcome {
	bs, err := localBranches(ctx, t.root)
	if err != nil || do == nil {
		return skippedCleanup("Cleanup blocked · unavailable")
	}
	for _, b := range bs {
		if b.branch != t.branch {
			continue
		}
		b.verify(ctx, do)
		if b.checkedPath != "" || !b.matchesReview(t) {
			break
		}
		if !archive {
			return deleteLocalBranch(ctx, b)
		}
		if !b.integrated {
			b.matchedChanges = b.sameMergedFiles(ctx)
		}
		if !b.bundleOK() {
			break
		}
		return archiveBranch(ctx, b)
	}
	return skippedCleanup("Cleanup blocked · branch evidence changed")
}
func (b bulkRun) receiptSummary() string {
	return fmt.Sprintf("%s removed · %d archived · %d deleted", quantity(b.treesDone, "tree"), b.archived, b.branchesDone)
}
func (b bulkRun) receiptText() string {
	return fmt.Sprintf("%s\n%s\n%d PRs protected at review\n%s · %s stored\n%s · %d pending\n\n%s", b.receiptSummary(), b.diskChange(), b.protectedPRs, quantity(b.backups, "file backup"), diskLabel((b.bytes+1023)/1024), b.counts(), len(b.targets)-b.next, safeLines(b.receipt))
}
func safeLines(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = safe(lines[i])
	}
	return strings.Join(lines, "\n")
}
