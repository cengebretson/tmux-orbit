package main

import (
	"context"
	"encoding/json"
	"testing"
)

func testJob(state, id, event, name string, number int) checkRun {
	r := checkRun{Name: name, Conclusion: state}
	w := &r.CheckSuite.WorkflowRun
	w.Workflow.ID, w.Event, w.RunNumber = id, event, number
	return r
}

func TestCancelledChecks(t *testing.T) {
	var commit checkCommit
	commit.StatusCheckRollup.State = "FAILURE"
	checks := &commit.StatusCheckRollup.Contexts
	checks.CheckRunCountsByState = []checkCount{{"CANCELLED", 2}, {"SUCCESS", 1}, {"SKIPPED", 3}, {"NEUTRAL", 1}, {"IN_PROGRESS", 6}}
	checks.Nodes = []checkRun{
		testJob("CANCELLED", "a", "push", "lint", 1),
		testJob("SUCCESS", "a", "push", "lint", 3),
		testJob("CANCELLED", "a", "push", "lint", 2),
	}
	p := pullRequest{Checks: commit.summary(t.Context(), nil), ReviewDecision: "APPROVED", MergeStateStatus: "CLEAN"}
	if label, _ := p.status(); label != "6 pending" || p.Checks.Superseded != 2 || p.Checks.Passed != 1 || !p.matches("#pending !#failing !#cancelled") || p.overviewGroup() != sectionCount {
		t.Fatalf("%s %+v", label, p.Checks)
	}
	p.Checks.Pending = 0
	if label, _ := p.status(); label != "CI passed" || p.overviewGroup() != completed {
		t.Fatal(label)
	}
	p.MergeStateStatus = "BLOCKED"
	if p.overviewGroup() == completed {
		t.Fatal("blocked merge marked ready")
	}
	checks.StatusContextCountsByState = []checkCount{{"ERROR", 1}}
	checks.CheckRunCountsByState = append(checks.CheckRunCountsByState, checkCount{"FAILURE", 1})
	p.Checks = commit.summary(t.Context(), nil)
	if label, _ := p.status(); label != "2 failed" || !p.matches("#failing") || p.overviewGroup() != attention {
		t.Fatal(label)
	}
}

func TestKeepUnverifiedCancellations(t *testing.T) {
	var commit checkCommit
	checks := &commit.StatusCheckRollup.Contexts
	checks.CheckRunCountsByState = []checkCount{{"CANCELLED", 1}, {"SUCCESS", 1}}
	for _, run := range []checkRun{
		testJob("SUCCESS", "b", "push", "lint", 3),
		testJob("SUCCESS", "a", "pull_request", "lint", 3),
		testJob("SUCCESS", "a", "push", "build", 3),
		testJob("SUCCESS", "a", "push", "lint", 2),
		testJob("SUCCESS", "a", "push", "lint", 1),
		testJob("SUCCESS", "", "push", "lint", 3),
	} {
		checks.Nodes = []checkRun{testJob("CANCELLED", "a", "push", "lint", 2), run}
		p := pullRequest{Checks: commit.summary(t.Context(), nil)}
		if label, color := p.status(); label != "1 cancelled" || color != peach || !p.matches("#cancelled !#failing") || p.overviewGroup() != attention {
			t.Errorf("%s for %+v", label, run)
		}
	}
}

func TestCancelledCheckPagination(t *testing.T) {
	commit := checkCommit{ID: "head"}
	checks := &commit.StatusCheckRollup.Contexts
	checks.CheckRunCountsByState = []checkCount{{"CANCELLED", 1}, {"SUCCESS", 1}}
	checks.Nodes = []checkRun{testJob("CANCELLED", "a", "push", "lint", 2)}
	checks.PageInfo.HasNextPage = true
	checks.PageInfo.EndCursor = "page"
	query := func(ctx context.Context, q string, v map[string]any, out any) error {
		if q != moreChecks || v["id"] != "head" || v["after"] != "page" {
			t.Fatal(v)
		}
		return json.Unmarshal([]byte(`{"node":{"statusCheckRollup":{"contexts":{"nodes":[{"name":"lint","conclusion":"SUCCESS","checkSuite":{"workflowRun":{"workflow":{"id":"a"},"event":"push","runNumber":3}}}]}}}}`), out)
	}
	if c := commit.summary(t.Context(), query); c.Partial || c.Superseded != 1 || c.Cancelled != 0 {
		t.Fatal(c)
	}
	if c := commit.summary(t.Context(), func(context.Context, string, map[string]any, any) error { return context.Canceled }); !c.Partial || c.Cancelled != 1 {
		t.Fatal(c)
	}
}
