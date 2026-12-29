package main

import (
	"bytes"

	"io"
	"os"

	"strings"
)

// This evidence applies only to the checkout. It cannot authorize deleting
// any Git ref. Never follow links or keep file contents in the model.
func (t worktree) checkoutOnly() bool {
	if t.branchOnly || t.path == "" || t.path != t.checkedPath {
		return false
	}
	if t.ignored == "" {
		return t.inspected && t.blocked == "" && (t.matchedChanges || t.retainLocal())
	}
	return t.ignoredOK &&
		t.blocked == "Ignored files" && t.ignored != "" && (t.integrated || t.matchedChanges || t.retainLocal())
}

func sameRegularFile(a, b string) bool {
	const limit = 4 << 20
	left, err := os.Lstat(a)
	if err != nil || !left.Mode().IsRegular() || left.Size() > limit {
		return false
	}
	right, err := os.Lstat(b)
	if err != nil || right.Mode() != left.Mode() || left.Size() != right.Size() || os.SameFile(left, right) {
		return false
	}
	read := func(path string, expected os.FileInfo) ([]byte, bool) {
		f, err := os.Open(path)
		if err != nil {
			return nil, false
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || !os.SameFile(expected, info) {
			return nil, false
		}
		data, err := io.ReadAll(io.LimitReader(f, limit+1))
		return data, err == nil && int64(len(data)) == expected.Size()
	}
	x, ok := read(a, left)
	if !ok {
		return false
	}
	y, ok := read(b, right)
	return ok && bytes.Equal(x, y)
}

func (t worktree) copyNotice() string {
	if !t.checkoutOnly() {
		return ""
	}
	var parts []string
	if t.retainLocal() {
		parts = append(parts, "Local commits stay on "+t.branch)
	}
	if t.plan.copies != "" {
		parts = append(parts, "Remove duplicate "+strings.ReplaceAll(t.plan.copies, "\x00", ", ")+" · copies stay in "+t.root)
	}
	if t.plan.generated != "" {
		parts = append(parts, "Discard generated "+strings.ReplaceAll(t.plan.generated, "\x00", ", "))
	}
	return strings.Join(parts, " · ")
}
