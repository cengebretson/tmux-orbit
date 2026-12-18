package main

import "context"

type checkSummary struct {
	Passed, Failed, Pending, Cancelled, Skipped, Neutral int
	Stale, ActionRequired, Superseded                    int
	Rollup                                               string
	Partial                                              bool
}

func (c checkSummary) needsAttention() bool {
	return c.Failed > 0 || c.Cancelled > 0 || c.Stale > 0 || c.ActionRequired > 0
}

type checkRun struct {
	Name, Conclusion string
	CheckSuite       struct {
		WorkflowRun struct {
			Event     string
			RunNumber int
			Workflow  struct{ ID string }
		}
	}
}

type checkContexts struct {
	connection[checkRun]
	CheckRunCountsByState, StatusContextCountsByState []checkCount
}
type checkCommit struct {
	ID                string
	StatusCheckRollup struct {
		State    string
		Contexts checkContexts
	}
}

const checkFields = `pageInfo{hasNextPage endCursor}
 nodes{... on CheckRun{name conclusion checkSuite{workflowRun{event runNumber workflow{id}}}}}`

const moreChecks = `query($id:ID!, $after:String!){
 node(id:$id){... on Commit{statusCheckRollup{contexts(first:100,after:$after){` + checkFields + `}}}}
}`

func (commit checkCommit) summary(ctx context.Context, do graphQuery) checkSummary {
	c := checkSummary{Rollup: commit.StatusCheckRollup.State}
	checks := commit.StatusCheckRollup.Contexts
	// The aggregate includes every page, even for commits with hundreds of jobs.
	for _, counts := range [][]checkCount{checks.CheckRunCountsByState, checks.StatusContextCountsByState} {
		for _, check := range counts {
			switch check.State {
			case "SUCCESS":
				c.Passed += check.Count
			case "SKIPPED":
				c.Skipped += check.Count
			case "NEUTRAL":
				c.Neutral += check.Count
			case "CANCELLED":
				c.Cancelled += check.Count
			case "STALE":
				c.Stale += check.Count
			case "ACTION_REQUIRED":
				c.ActionRequired += check.Count
			case "FAILURE", "ERROR", "TIMED_OUT", "STARTUP_FAILURE":
				c.Failed += check.Count
			default:
				c.Pending += check.Count
			}
		}
	}
	if c.Cancelled == 0 {
		return c
	}

	// Only look for replacements within this immutable commit. Never follow a
	// moving PR head or hide a cancellation when the check list is incomplete.
	runs := checks.Nodes
	seen := map[string]bool{}
	for page := checks.PageInfo; page.HasNextPage; {
		var result struct{ Node checkCommit }
		cursor := page.EndCursor
		if cursor == "" || seen[cursor] || commit.ID == "" || do(ctx, moreChecks, map[string]any{"id": commit.ID, "after": cursor}, &result) != nil {
			c.Partial = true
			return c
		}
		seen[cursor] = true
		next := result.Node.StatusCheckRollup.Contexts
		if len(next.Nodes) == 0 {
			c.Partial = true
			return c
		}
		runs = append(runs, next.Nodes...)
		page = next.PageInfo
	}

	// A matching name alone is ambiguous across workflows, triggers and apps.
	type job struct{ workflow, event, name string }
	latest := map[job]int{}
	var cancelled []checkRun
	for _, r := range runs {
		w := r.CheckSuite.WorkflowRun
		if r.Conclusion == "CANCELLED" {
			cancelled = append(cancelled, r)
		}
		if r.Conclusion == "SUCCESS" && w.Workflow.ID != "" && w.Event != "" && r.Name != "" {
			key := job{w.Workflow.ID, w.Event, r.Name}
			latest[key] = max(latest[key], w.RunNumber)
		}
	}
	if len(cancelled) != c.Cancelled {
		c.Partial = true
		return c
	}
	for _, r := range cancelled {
		w := r.CheckSuite.WorkflowRun
		if w.RunNumber > 0 && latest[job{w.Workflow.ID, w.Event, r.Name}] > w.RunNumber {
			c.Superseded++
			c.Cancelled--
		}
	}
	return c
}
