package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// File equivalence can justify keeping a tip outside refs/heads, never losing it.
func (t worktree) archiveOnly() bool {
	return t.branchOnly && t.checkedPath == "" && t.blocked == "" && t.ignored == "" &&
		!t.integrated && t.matchedChanges && t.mergeOID != "" && t.base != "" &&
		(len(t.head) == 40 || len(t.head) == 64) && t.branch != "" && t.branch != t.base
}

func (t worktree) archiveRef() string {
	return "refs/orbit/archive/" + t.branch + "/" + t.head
}

// A detached HEAD during a rebase may hide a branch still in use.
func (t worktree) archiveAvailable(ctx context.Context) bool {
	common, err := treeGit(ctx, t.root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil || !filepath.IsAbs(common) {
		return false
	}
	dirs := []string{common}
	linked := filepath.Join(common, "worktrees")
	entries, err := os.ReadDir(linked)
	if err != nil && !os.IsNotExist(err) {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			return false
		}
		dirs = append(dirs, filepath.Join(linked, entry.Name()))
	}
	for _, dir := range dirs {
		head, err := os.ReadFile(filepath.Join(dir, "HEAD"))
		if err != nil || strings.TrimSpace(string(head)) == "ref: refs/heads/"+t.branch {
			return false
		}
		for _, name := range []string{"rebase-apply", "rebase-merge", "BISECT_START", "sequencer"} {
			if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
				return false
			}
		}
	}
	return true
}

// Only a separately confirmed, unchecked-out local branch with no remote
// namesake can take this path. Never include it in Select safe.
func (t worktree) unpublishedArchive() bool {
	return t.branchOnly && t.localOnly && !t.eligible() && t.checkedPath == "" && t.remoteHead == "gone" && t.verified && !t.protected && t.pendingCheck == "" && t.blocked == "" && t.open == 0 && t.merged == 0 && validCommit(t.defaultOID) && validCommit(t.head) && t.branch != "" && t.upstream == ""
}
func archiveUnpublished(ctx context.Context, t worktree, do graphQuery) cleanupOutcome {
	if !t.unpublishedArchive() || do == nil {
		return skippedCleanup("Archive blocked")
	}
	branches, err := localBranches(ctx, t.root)
	if err != nil {
		return skippedCleanup("Archive blocked · repository unavailable")
	}
	for _, b := range branches {
		if b.branch != t.branch {
			continue
		}
		b.verify(ctx, do)
		if b.head == t.head && b.repo == t.repo && b.unpublishedArchive() && b.defaultOID == t.defaultOID && b.archiveAvailable(ctx) {
			return moveToRecovery(ctx, b)
		}
	}
	return skippedCleanup("Archive blocked · branch changed")
}
func archiveBranch(ctx context.Context, t worktree) cleanupOutcome {
	if !t.branchOnly || (!t.archiveOnly() && !t.integrated) || !t.eligible() || !t.archiveAvailable(ctx) {
		return skippedCleanup("Cleanup blocked · check worktrees and Git operations")
	}
	return moveToRecovery(ctx, t)
}
func (t worktree) independentBranch(ctx context.Context) bool {
	upstreams, err := treeGit(ctx, t.root, "for-each-ref", "--format=%(upstream)", "refs/heads/")
	return err == nil && !strings.Contains("\n"+upstreams+"\n", "\nrefs/heads/"+t.branch+"\n")
}

func moveToRecovery(ctx context.Context, t worktree) cleanupOutcome {
	src := "refs/heads/" + t.branch
	if !t.independentBranch(ctx) {
		return skippedCleanup("Archive blocked · check dependent branches")
	}
	check, err := treeGit(ctx, t.root, "for-each-ref", "--format=%(refname)%00%(objectname)%00%(symref)%00%(worktreepath)", src)
	if err != nil || check != src+"\x00"+t.head+"\x00\x00" {
		return skippedCleanup("Cleanup blocked · branch changed or in use")
	}
	// Atomic create and compare-and-delete. A collision or moved tip aborts both.
	pins, err := logPins(ctx, t, t.root, src)
	if err != nil {
		return failedCleanup("Git refused reflog backup")
	}
	input := fmt.Sprintf("start\n%soption no-deref\ncreate %s %s\noption no-deref\ndelete %s %s\nprepare\ncommit\n", pins, t.archiveRef(), t.head, src, t.head)
	if _, err := treeGitInput(ctx, t.root, input, "update-ref", "--stdin"); err != nil {
		return failedCleanup("Git refused local archive")
	}
	return cleanupOutcome{state: completedAction, branchArchived: true, message: "Archived local branch · " + t.archiveRef()}
}
