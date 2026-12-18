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

func archiveBranch(ctx context.Context, t worktree) result {
	if !t.archiveOnly() || !t.eligible() || !t.archiveAvailable(ctx) {
		return "Cleanup blocked · check worktrees and Git operations"
	}
	src := "refs/heads/" + t.branch
	check, err := treeGit(ctx, t.root, "for-each-ref", "--format=%(refname)%00%(objectname)%00%(symref)%00%(worktreepath)", src)
	if err != nil || check != src+"\x00"+t.head+"\x00\x00" {
		return "Cleanup blocked · branch changed or in use"
	}
	// Atomic create and compare-and-delete. A collision or moved tip aborts both.
	input := fmt.Sprintf("start\noption no-deref\ncreate %s %s\noption no-deref\ndelete %s %s\nprepare\ncommit\n", t.archiveRef(), t.head, src, t.head)
	if _, err := treeGitInput(ctx, t.root, input, "update-ref", "--stdin"); err != nil {
		return "Git refused local archive"
	}
	return result("Archived local branch · " + t.archiveRef())
}
