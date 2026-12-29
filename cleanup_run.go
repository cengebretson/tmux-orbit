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
func (b *bulkRun) execute(ctx context.Context, t worktree, inUse func(context.Context, string) bool) result {
	switch b.extra {
	case "tree-local-archive":
		return archiveUnpublished(ctx, t, b.do)
	case "tree-stop":
		return t.stopStack(ctx)
	case "restore":
		return b.restore.restore(ctx)
	}
	if b.bundle && !t.bundleOK() {
		return "Cleanup blocked · not eligible for archive"
	}
	if b.extra == "tree-backup" || b.bundle && !t.branchOnly {
		trees, err := linkedTrees(ctx, t.root)
		if err != nil {
			return "Backup blocked · missing repository"
		}
		ok := false
		for _, item := range trees {
			if item.path == t.path && item.head == t.head && item.branch == t.branch && item.blocked == "" {
				ok = true
			}
		}
		if !ok {
			return "Backup blocked · checkout changed"
		}
		if b.bundle {
			if inUse(ctx, t.path) {
				return "Cleanup blocked · checkout in use"
			}
			if v, err := treeGit(ctx, t.root, "for-each-ref", "--format=%(refname)", t.archiveRef()); err != nil || v != "" {
				return "Cleanup blocked · check archive destination"
			}
		}
		v, err := t.snapshot(ctx)
		if err != nil {
			return "Git cleanup cancelled · file backup failed"
		}
		b.bytes += v.bytes
		b.backups++
		b.receipt += fmt.Sprintf("Files  %s  ·  %s\n", v.file, diskLabel((v.bytes+1023)/1024))
		if !b.bundle {
			return result("Saved files · " + diskLabel((v.bytes+1023)/1024))
		}
		pins, err := logPins(ctx, t, t.path, "HEAD")
		if err != nil {
			return "Cleanup blocked · checkout log unavailable"
		}
		if pins != "" {
			if _, err = treeGitInput(ctx, t.root, "start\n"+pins+"prepare\ncommit\n", "update-ref", "--stdin"); err != nil {
				return "Git refused checkout log backup"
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
		if outcome != "Removed worktree · kept local branch" {
			return outcome
		}
	}
	outcome := archiveAfterReview(short, t, b.do)
	if t.branchOnly {
		return outcome
	}
	if strings.HasPrefix(string(outcome), "Archived ") {
		return result("Removed worktree · archived branch · " + t.archiveRef())
	}
	return result("Removed worktree · kept branch · " + string(outcome))
}
func archiveAfterReview(ctx context.Context, t worktree, do graphQuery) result {
	bs, err := localBranches(ctx, t.root)
	if err != nil || do == nil {
		return "Cleanup blocked · unavailable"
	}
	for _, b := range bs {
		if b.branch != t.branch {
			continue
		}
		b.verify(ctx, do)
		if b.checkedPath != "" || b.repo != t.repo || b.head != t.head || b.remoteHead != t.remoteHead || b.base != t.base || b.mergeOID != t.mergeOID || b.merged != t.merged || b.upstream != t.upstream || b.orphan != t.orphan || b.defaultOID != t.defaultOID || b.integrated != t.integrated {
			break
		}
		if !b.integrated {
			b.matchedChanges = b.sameMergedFiles(ctx)
		}
		if !b.bundleOK() {
			break
		}
		return archiveBranch(ctx, b)
	}
	return "Cleanup blocked · branch evidence changed"
}
func (b bulkRun) receiptSummary() string {
	return fmt.Sprintf("%d trees removed · %d archived · %d deleted", b.treesDone, b.archived, b.branchesDone)
}
func (b bulkRun) receiptText() string {
	return fmt.Sprintf("%s\n%d PRs protected at review\n%d file backups · %s stored\n%d skipped · %d failed · %d pending\n\n%s", b.receiptSummary(), b.protectedPRs, b.backups, diskLabel((b.bytes+1023)/1024), b.next-b.removed-b.failed, b.failed, len(b.targets)-b.next, safeLines(b.receipt))
}
func safeLines(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = safe(lines[i])
	}
	return strings.Join(lines, "\n")
}
