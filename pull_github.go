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
	refreshPending                         bool
	DiscussionID                           string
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
	State                                       string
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
			Nodes      []struct {
				Author ghName
				URL    string
			}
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
		if p.DiscussionID == "" && len(t.Comments.Nodes) > 0 {
			if _, id, ok := strings.Cut(t.Comments.Nodes[0].URL, "#discussion_r"); ok && ids.MatchString(id) {
				p.DiscussionID = id
			}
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

// Search for stable IDs first. The nested review and CI fields are much
// slower when GitHub resolves every PR in a single search request.
const pullQuery = `query($query:String!, $after:String) {
 search(type: ISSUE, query:$query, first:50, after:$after) {
  issueCount pageInfo {hasNextPage endCursor}
  nodes { ... on PullRequest {id} }
 }
}`

const pullNodesQuery = `query($ids:[ID!]!) {
 nodes(ids:$ids) { ... on PullRequest {
   state
   author{login} comments{totalCount} id number title url baseRefName baseRefOid headRefOid headRefName reviewDecision mergeable mergeStateStatus isDraft updatedAt
   repository {nameWithOwner} headRepository {nameWithOwner}
   labels(first:50) {nodes{name color} pageInfo{hasNextPage}}
   reviewRequests(first:50) {nodes{requestedReviewer{... on User{login} ... on Team{slug} ... on Bot{login}}} pageInfo{hasNextPage}}
   commits(last:1){nodes{commit{id statusCheckRollup{state contexts(first:100){
    ` + checkFields + `
    checkRunCountsByState{state count} statusContextCountsByState{state count}
   }}}}}
   reviewThreads(first:100){nodes{isResolved comments(first:1){totalCount nodes{url author{login}}}} pageInfo{hasNextPage}}
  }}
}`

type graphQuery func(context.Context, string, map[string]any, any) error
type pullProvider func(context.Context, string, string) ([]pullRequest, error)

func githubProvider(token string) (pullProvider, error) {
	client, err := api.NewGraphQLClient(api.ClientOptions{Host: "github.com", AuthToken: token, Timeout: 15 * time.Second})
	if err != nil {
		return nil, err
	}
	// One budget across all repositories, requested reviews and CI pages.
	do := limitPullQueries(client.DoWithContext)
	return func(ctx context.Context, repo, _ string) ([]pullRequest, error) {
		if repo, review := strings.CutPrefix(repo, reviewPrefix); review {
			return searchPulls(ctx, do, repo, true)
		}
		return queryPulls(ctx, do, repo)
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
	seen := map[string]bool{}
	for {
		var result struct {
			Search struct {
				IssueCount int
				Nodes      []struct{ ID string }
				PageInfo   pageInfo
			}
		}
		if err := do(ctx, pullQuery, vars, &result); err != nil {
			return nil, err
		}
		if result.Search.Nodes == nil {
			return nil, errors.New("missing pull request search results")
		}
		ids := make([]string, len(result.Search.Nodes))
		for i, g := range result.Search.Nodes {
			if g.ID == "" || seen[g.ID] {
				return nil, errors.New("missing or duplicate pull request")
			}
			seen[g.ID] = true
			ids[i] = g.ID
		}
		rows, err := pullDetailsPage(ctx, do, ids, review)
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
		page := result.Search.PageInfo
		if !page.HasNextPage || len(out) >= 1000 {
			if len(out) < result.Search.IssueCount {
				return out, fmt.Errorf("partial search: %d results", len(out))
			}
			return out, nil
		}
		if len(ids) == 0 || page.EndCursor == "" || page.EndCursor == vars["after"] {
			return nil, errors.New("invalid cursor")
		}
		vars["after"] = page.EndCursor
	}
}

// Shared by authored and review searches during a refresh.
const pullConcurrency = 4

func limitPullQueries(do graphQuery) graphQuery {
	slots := make(chan struct{}, pullConcurrency)
	return func(ctx context.Context, q string, v map[string]any, out any) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case slots <- struct{}{}:
			defer func() { <-slots }()
			return do(ctx, q, v, out)
		}
	}
}

// Balance batches without exceeding the original 20 PRs per detail query.
// Each worker owns a distinct slice, preserving search order on completion.
func pullDetailsPage(ctx context.Context, do graphQuery, ids []string, review bool) ([]pullRequest, error) {
	rows := make([]pullRequest, len(ids))
	// Avoid a request per PR for small lists.
	const targetBatch = 3
	batches := min(pullConcurrency, (len(ids)+targetBatch-1)/targetBatch)
	errs := make([]error, batches)
	parallel(batches, func(i int) {
		start, end := i*len(ids)/batches, (i+1)*len(ids)/batches
		var data struct{ Nodes []ghPull }
		if err := do(ctx, pullNodesQuery, map[string]any{"ids": ids[start:end]}, &data); err != nil {
			errs[i] = err
			return
		}
		if len(data.Nodes) != end-start {
			errs[i] = errors.New("incomplete pull request batch")
			return
		}
		for j, g := range data.Nodes {
			if g.ID != ids[start+j] || g.Number == 0 || g.State != "OPEN" {
				errs[i] = errors.New("pull request changed during refresh")
				return
			}
			p := g.convert(ctx, do)
			p.ForReview = review
			rows[start+j] = p
		}
	})
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return rows, nil
}
