package main

import (
	"context"
	"fmt"
	"strings"
)

// A head-name lookup misses sync branches and branches supporting a stack.
type openHead struct {
	Number                               int
	HeadRefName, HeadRefOid, BaseRefName string
	HeadRepository                       ghName
}
type openIndex struct {
	heads    []openHead
	complete bool
}

func openHeads(ctx context.Context, do graphQuery, repo string) openIndex {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok || do == nil {
		return openIndex{}
	}
	const query = "query($owner:String!,$name:String!,$after:String){repository(owner:$owner,name:$name){open:pullRequests(states:[OPEN],first:100,after:$after,orderBy:{field:CREATED_AT,direction:ASC}){pageInfo{hasNextPage endCursor} nodes{number headRefName headRefOid baseRefName headRepository{nameWithOwner}}}}}"
	var idx openIndex
	var after any
	for page := 0; page < 100; page++ {
		var data struct {
			Repository struct {
				Open struct {
					Nodes    []openHead
					PageInfo *pageInfo
				}
			}
		}
		if do(ctx, query, map[string]any{"owner": owner, "name": name, "after": after}, &data) != nil {
			return idx
		}
		p := data.Repository.Open
		if p.Nodes == nil || p.PageInfo == nil {
			return idx
		}
		for _, pr := range p.Nodes {
			if pr.Number <= 0 || !validCommit(pr.HeadRefOid) || pr.HeadRefName == "" || pr.BaseRefName == "" {
				return idx
			}
			idx.heads = append(idx.heads, pr)
		}
		if !p.PageInfo.HasNextPage {
			idx.complete = true
			break
		}
		if p.PageInfo.EndCursor == "" || p.PageInfo.EndCursor == after {
			return idx
		}
		after = p.PageInfo.EndCursor
	}
	return idx
}
func (idx openIndex) reconcile(ctx context.Context, t *worktree) {
	t.prMatch, t.prTip = "", ""
	if !idx.complete {
		t.verified = false
		t.verification = "Open PR scan incomplete"
	}
	best := 0
	for _, p := range idx.heads {
		same := strings.EqualFold(p.HeadRepository.NameWithOwner, t.repo)
		rank, why := 0, ""
		switch {
		case same && p.HeadRefName == t.branch:
			rank, why = 4, "Branch"
		case p.HeadRefOid == t.head:
			rank, why = 3, "Same commit"
		case same && t.upstream == "origin/"+p.HeadRefName:
			rank, why = 2, "Tracking"
		case p.BaseRefName == t.branch:
			rank, why = 1, "PR base"
		}
		if rank == 0 || rank < best {
			continue
		}
		if rank == best {
			t.prMatch = "Multiple PRs"
			continue
		}
		best = rank
		t.open, t.prMatch, t.prTip = p.Number, why, p.HeadRefOid
		t.merged, t.base, t.mergeOID, t.defaultOID = 0, "", "", ""
	}
	if best > 1 && t.prMatch != "Multiple PRs" {
		if t.head == t.prTip {
			t.prMatch = "Exact head"
		} else if _, err := treeGit(ctx, t.root, "merge-base", "--is-ancestor", t.prTip, t.head); err == nil {
			t.prMatch = "Ahead of PR"
		} else {
			t.prMatch = "Different tip"
		}
	}
}
func (t worktree) prLabel() string {
	if t.prMatch == "Multiple PRs" {
		return t.prMatch
	}
	return fmt.Sprintf("#%d · %s", t.open, t.prMatch)
}
