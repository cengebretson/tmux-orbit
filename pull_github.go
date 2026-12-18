package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/auth"
)

// Keep the wire format compatible with JSON reports. Missing data must never
// turn into an approval or passing check.
type pullRequest struct {
	ForReview                              bool
	Author, Change                         string
	ChangedAt                              int64
	CommentCount                           *int
	Base, BaseOID, HeadOID, NodeID         string
	Number                                 int
	Title, URL, Repository                 string
	Branch, HeadRepository                 string
	ReviewDecision, MergeStateStatus       string
	IsDraft, HasMergeConflicts, Incomplete bool
	LabelColors                            map[string]string
	Labels, RequestedReviewers             []string
	CopilotUnresolved, ReviewerThreads     int
	Checks                                 checkSummary
	Jira                                   struct{ Key, Status, URL string }
	UpdatedAt                              time.Time
	IdleDays                               int
}

type pageInfo struct {
	HasNextPage bool
	EndCursor   string
}
type connection[T any] struct {
	Nodes    []T
	PageInfo pageInfo
}
type ghName struct{ Name, Login, Slug, NameWithOwner, Color string }
type checkCount struct {
	State string
	Count int
}
type ghPull struct {
	Author                                      ghName
	Comments                                    struct{ TotalCount int }
	BaseRefName, BaseRefOid, HeadRefOid, ID     string
	Number                                      int
	Title, URL, HeadRefName                     string
	ReviewDecision, Mergeable, MergeStateStatus string
	Repository, HeadRepository                  ghName
	IsDraft                                     bool
	UpdatedAt                                   time.Time
	Labels                                      connection[ghName]
	ReviewRequests                              connection[struct{ RequestedReviewer ghName }]
	ReviewThreads                               connection[struct {
		IsResolved bool
		Comments   struct {
			TotalCount int
			Nodes      []struct{ Author ghName }
		}
	}]
	Commits connection[struct {
		Commit checkCommit
	}]
}

func (g ghPull) convert(ctx context.Context, do graphQuery) pullRequest {
	comments := g.Comments.TotalCount
	for _, thread := range g.ReviewThreads.Nodes {
		comments += thread.Comments.TotalCount
	}
	p := pullRequest{
		Author: g.Author.Login, CommentCount: &comments,
		Base: g.BaseRefName, BaseOID: g.BaseRefOid, HeadOID: g.HeadRefOid, NodeID: g.ID,
		Number: g.Number, Title: g.Title, URL: g.URL,
		Repository: g.Repository.NameWithOwner, HeadRepository: g.HeadRepository.NameWithOwner,
		Branch: g.HeadRefName, ReviewDecision: g.ReviewDecision, IsDraft: g.IsDraft,
		UpdatedAt: g.UpdatedAt, MergeStateStatus: g.MergeStateStatus,
		HasMergeConflicts: g.Mergeable == "CONFLICTING" || g.MergeStateStatus == "DIRTY",
	}
	p.Incomplete = g.ReviewThreads.PageInfo.HasNextPage || g.Labels.PageInfo.HasNextPage || g.ReviewRequests.PageInfo.HasNextPage
	for _, l := range g.Labels.Nodes {
		p.Labels = append(p.Labels, l.Name)
		if l.Color != "" {
			if p.LabelColors == nil {
				p.LabelColors = make(map[string]string)
			}
			p.LabelColors[l.Name] = l.Color
		}
	}
	for _, r := range g.ReviewRequests.Nodes {
		v := r.RequestedReviewer
		if name := first(v.Login, v.Slug); name != "" {
			p.RequestedReviewers = append(p.RequestedReviewers, name)
		}
	}
	for _, t := range g.ReviewThreads.Nodes {
		if t.IsResolved {
			continue
		}
		if len(t.Comments.Nodes) > 0 && strings.Contains(strings.ToLower(t.Comments.Nodes[0].Author.Login), "copilot") {
			p.CopilotUnresolved++
		} else {
			p.ReviewerThreads++
		}
	}
	for _, c := range g.Commits.Nodes {
		p.Checks = c.Commit.summary(ctx, do)
		p.Incomplete = p.Incomplete || p.Checks.Partial
	}
	return p
}

const pullQuery = `query($query:String!, $after:String) {
 search(type: ISSUE, query:$query, first:20, after:$after) {
  issueCount pageInfo {hasNextPage endCursor}
  nodes { ... on PullRequest {
   author{login} comments{totalCount} id number title url baseRefName baseRefOid headRefOid headRefName reviewDecision mergeable mergeStateStatus isDraft updatedAt
   repository {nameWithOwner} headRepository {nameWithOwner}
   labels(first:50) {nodes{name color} pageInfo{hasNextPage}}
   reviewRequests(first:50) {nodes{requestedReviewer{... on User{login} ... on Team{slug} ... on Bot{login}}} pageInfo{hasNextPage}}
   commits(last:1){nodes{commit{id statusCheckRollup{state contexts(first:100){
    ` + checkFields + `
    checkRunCountsByState{state count} statusContextCountsByState{state count}
   }}}}}
   reviewThreads(first:100){nodes{isResolved comments(first:1){totalCount nodes{author{login}}}} pageInfo{hasNextPage}}
  }}
 }
}`

type graphQuery func(context.Context, string, map[string]any, any) error
type pullProvider func(context.Context, string, string) ([]pullRequest, error)

func githubProvider(token string) (pullProvider, error) {
	client, err := api.NewGraphQLClient(api.ClientOptions{Host: "github.com", AuthToken: token, Timeout: 15 * time.Second})
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, repo, _ string) ([]pullRequest, error) {
		if repo, review := strings.CutPrefix(repo, reviewPrefix); review {
			return searchPulls(ctx, client.DoWithContext, repo, true)
		}
		return queryPulls(ctx, client.DoWithContext, repo)
	}, nil
}

func githubToken() string { token, _ := auth.TokenForHost("github.com"); return token }

func queryPulls(ctx context.Context, do graphQuery, repo string) ([]pullRequest, error) {
	return searchPulls(ctx, do, repo, false)
}

const reviewPrefix = "review-requested:"

func searchPulls(ctx context.Context, do graphQuery, repo string, review bool) ([]pullRequest, error) {
	query := "is:pr is:open author:@me sort:updated-desc"
	if review {
		query = "is:pr is:open review-requested:@me -author:@me sort:updated-desc"
	}
	if repo != "" {
		query += " repo:" + repo
	}
	vars := map[string]any{"query": query}
	var out []pullRequest
	for {
		var result struct {
			Search struct {
				IssueCount int
				Nodes      []ghPull
				PageInfo   pageInfo
			}
		}
		if err := do(ctx, pullQuery, vars, &result); err != nil {
			return nil, err
		}
		for _, g := range result.Search.Nodes {
			if g.Number == 0 {
				return nil, errors.New("missing pull request")
			}
			p := g.convert(ctx, do)
			p.ForReview = review
			out = append(out, p)
		}
		page := result.Search.PageInfo
		if !page.HasNextPage || len(out) >= 1000 {
			if len(out) < result.Search.IssueCount {
				return out, fmt.Errorf("partial search: %d results", len(out))
			}
			return out, nil
		}
		if page.EndCursor == "" || page.EndCursor == vars["after"] {
			return nil, errors.New("invalid cursor")
		}
		vars["after"] = page.EndCursor
	}
}
