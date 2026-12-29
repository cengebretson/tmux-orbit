package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testWorkerSocket(t *testing.T) (*branchReplies, string) {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "orbit-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(dir) })
	path := filepath.Join(dir, "worker.sock")
	var replies branchReplies
	l := replies.listen(path)
	if l == nil {
		t.Fatal("no socket")
	}
	t.Cleanup(func() { l.Close() })
	return &replies, path
}

func TestWorkerBranchSharing(t *testing.T) {
	replies, path := testWorkerSocket(t)
	ctx := context.Background()
	vars := map[string]any{"b0": "feature"}
	worker := replies.publish("account", treeResponse("abc", "OPEN"))
	var data json.RawMessage
	if err := worker(ctx, "query", vars, &data); err != nil {
		t.Fatal(err)
	}
	direct := func(context.Context, string, map[string]any, any) error { return context.Canceled }
	check := func(token string, v map[string]any, hit bool) {
		t.Helper()
		var result json.RawMessage
		err := sharedBranches(path, token, direct)(ctx, "query", v, &result)
		if (err == nil) != hit || hit && string(result) != string(data) {
			t.Fatal("unexpected reply", err)
		}
	}
	check("account", vars, true)
	check("different", vars, false)
	check("account", map[string]any{"b0": "other"}, false)
	check("account", map[string]any{"after": nil}, false)
	replies.mu.Lock()
	replies.rows[branchKey("account", "query", vars)] = &branchReply{at: time.Now().Add(-time.Minute), ready: make(chan struct{}), data: data}
	close(replies.rows[branchKey("account", "query", vars)].ready)
	replies.mu.Unlock()
	check("account", vars, false)
	replies.publish("account", direct)(ctx, "query", vars, &data)
	check("account", vars, false)
}

func TestLikelyPRWaitsForVerifiedHead(t *testing.T) {
	head := strings.Repeat("a", 40)
	for _, tc := range []struct {
		name                string
		full, open, inspect bool
	}{
		{"verified", false, true, false}, {"closed", false, false, true}, {"forced", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := worktree{branchOnly: true, repo: "org/app", branch: "feature", head: head, assessment: assessment{checkedPath: "/demo"}}
			item := b
			item.branchOnly = false
			item.path = "/demo"
			plan := scanPlan{full: tc.full, open: map[checkout]bool{{b.repo, b.branch}: true}}
			client := func() graphQuery {
				time.Sleep(25 * time.Millisecond)
				return func(ctx context.Context, q string, v map[string]any, out any) error {
					if _, ok := v["after"]; ok && tc.open {
						return json.Unmarshal([]byte(`{"repository":{"open":{"nodes":[{"number":7,"headRefName":"feature","headRefOid":"`+head+`","baseRefName":"main","headRepository":{"nameWithOwner":"org/app"}}],"pageInfo":{"hasNextPage":false}}}}`), out)
					}
					return treeResponse(head, "OPEN")(ctx, q, v, out)
				}
			}
			u := plan.start(treeUpdate{items: []worktree{item}, branches: []worktree{b}}, true, client, func(t *worktree, _ context.Context) { t.dirty = true })
			for u.next != nil {
				u = u.next().(treeUpdate)
			}
			if u.items[0].dirty != tc.inspect {
				t.Fatal("unexpected inspection", u.items[0].blocked)
			}
		})
	}
}

func TestInspectionSchedule(t *testing.T) {
	now := time.Now()
	slots := map[time.Duration]bool{}
	for i := range 100 {
		path := string(rune(i))
		delay := inspectionDue(path, now, false).Sub(now)
		if delay <= 0 || delay > inspectionLimit || inspectionDue(path, now, true).Sub(now) != inspectionLimit {
			t.Fatal(delay)
		}
		slots[delay] = true
	}
	if len(slots) != 5 {
		t.Fatal(slots)
	}
}
