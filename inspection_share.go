package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"path/filepath"
	"strings"
	"time"
)

// Share negative evidence only. No inspected flag, approved ignored files,
// merge evidence or action targets cross the socket.
type fileBlocker struct {
	At                            time.Time
	HeadMoved                     int64
	Dirty, WorkerMatch, UniqueEnv bool
	Ignored, BlockedPath          string
}

func blockerKey(token string, t worktree) [32]byte {
	return sha256.Sum256([]byte("files-v1\x00" + token + "\x00" + hintID(t)))
}

func (r *branchReplies) publishBlockers(token string, rows map[string]inspection) {
	snapshot := make(map[[32]byte]inspection)
	for _, v := range rows {
		t := v.item
		if !t.inspected && !t.ignoredOK && (t.dirty || t.blocked == "Ignored files" && t.ignored != "") {
			snapshot[blockerKey(token, t)] = v
		}
	}
	r.mu.Lock()
	r.blockers = snapshot
	r.mu.Unlock()
}

func (v inspection) blocker(now time.Time) (fileBlocker, bool) {
	if v.at.After(now) || now.Sub(v.at) >= inspectionLimit || !now.Before(v.due) {
		return fileBlocker{}, false
	}
	if stamp, ok := inspectionStamp(v.item.path, v.dir); !ok || stamp != v.stamp {
		return fileBlocker{}, false
	}
	t := v.item
	return fileBlocker{At: v.at, HeadMoved: t.headMoved, Dirty: t.dirty, WorkerMatch: t.workerMatch, UniqueEnv: t.plan.uniqueEnv, Ignored: t.ignored, BlockedPath: t.plan.blockedPath}, true
}

func (b fileBlocker) apply(t *worktree, now time.Time) bool {
	if b.At.After(now) || now.Sub(b.At) >= inspectionLimit || (!b.Dirty && b.Ignored == "") {
		return false
	}
	if b.BlockedPath != "" && (!filepath.IsLocal(b.BlockedPath) || safe(b.BlockedPath) != b.BlockedPath) {
		return false
	}
	for name := range strings.SplitSeq(b.Ignored, "\x00") {
		if name != "" && (!filepath.IsLocal(name) || safe(name) != name) {
			return false
		}
	}
	t.fileCheck, t.headMoved = b.At, b.HeadMoved
	t.dirty, t.workerMatch, t.ignored = b.Dirty, b.WorkerMatch, b.Ignored
	t.plan = ignoredPlan{uniqueEnv: b.UniqueEnv, blockedPath: b.BlockedPath}
	t.inspected, t.ignoredOK = false, false
	t.blocked = "Ignored files"
	if b.Dirty {
		t.blocked = "Local changes"
	}
	return true
}

func dashboardInspection(path, token string) func(*worktree, context.Context) {
	if token == "" || path == "" || !checkPrivate(filepath.Dir(path)) {
		return (*worktree).inspect
	}
	return func(t *worktree, ctx context.Context) {
		if t.blocked != "" {
			return
		}
		var b fileBlocker
		if json.Unmarshal(readWorkerReply(ctx, path, blockerKey(token, *t)), &b) == nil && b.apply(t, time.Now()) {
			return
		}
		t.inspect(ctx)
	}
}
