package main

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestReviewInbox(t *testing.T) {
	m := pullFixture()
	c := m.pr.pullConfig
	if !c.reviews || parsePullConfig(map[string]string{"@orbit-pr-provider": "github", "@orbit-pr-reviews": "off"}, "").reviews {
		t.Fatal("review settings")
	}
	fetch := func(ctx context.Context, repo, dir string) ([]pullRequest, error) {
		return []pullRequest{{Repository: "org/app", Number: 7, Title: "Requested review", ForReview: true, Author: "alex"}}, nil
	}
	u := preparePulls(c, map[string]string{"org/app": ""}, nil, func(ctx context.Context, repo, dir string) ([]pullRequest, error) {
		if repo == reviewPrefix+"org/app" {
			return fetch(ctx, repo, dir)
		}
		return []pullRequest{{Repository: "org/app", Number: 3, Title: "Authored"}}, nil
	}, "", true)
	m.Update(u.next())
	if len(m.pullRows("#reviews alex")) != 1 || len(m.pullRows("#mine")) != 1 || !strings.Contains(ansi.Strip(m.render()), "Your review") {
		t.Fatal("review group")
	}
	if m.pullRows("#reviews")[0].pr.overviewGroup() != attention {
		t.Fatal("review request missing")
	}
}

func TestPullChangeSignals(t *testing.T) {
	now := time.Now()
	one, three := 1, 3
	p := pullRequest{Repository: "org/app", Number: 42, CommentCount: &one, ReviewerThreads: 1, Title: "A change"}
	items := []pullRequest{p}
	items[0].CommentCount = &three
	items[0].ReviewerThreads = 0
	items[0].ReviewDecision = "APPROVED"
	items[0].Checks.Failed = 1
	recordChanges(items, []pullRequest{p}, now)
	for _, s := range []string{"Approved", "CI failed", "2 new comments", "1 fewer open thread"} {
		if !strings.Contains(items[0].Change, s) {
			t.Fatal(items[0].Change)
		}
	}
	quiet := []pullRequest{items[0]}
	quiet[0].Change = ""
	recordChanges(quiet, items, now.Add(time.Minute))
	if !quiet[0].matches("#changed") || quiet[0].ChangedAt != now.Unix() {
		t.Fatal("lost change")
	}
	fresh := []pullRequest{p}
	fresh[0].Incomplete = true
	recordChanges(fresh, items, now)
	if fresh[0].Change != "" {
		t.Fatal("partial snapshot")
	}
	m := smartFixture()
	m.visit = fmt.Sprintf("%d:", now.Unix()-10)
	items[0].Checks.Failed = 0
	m.pr.items = items
	m.rebuild()
	if m.totals[away] != 1 || !strings.Contains(ansi.Strip(m.render()), "PR #42") {
		t.Fatal("missing PR recap")
	}
	m.visit = fmt.Sprintf("%d:", now.Unix()+10)
	m.rebuild()
	if m.totals[away] != 0 {
		t.Fatal("repeated recap")
	}
}
