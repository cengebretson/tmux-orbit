package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type assessment struct {
	pendingCheck                                       string
	mergeOID                                           string
	matchedChanges                                     bool
	remoteHead                                         string
	localOnly                                          bool
	upstream, checkedPath, ignored, base, verification string
	committed                                          int64
	ahead                                              int
	protected, orphan, integrated, dirty, verified     bool
}

func protectedBranch(name string, patterns []string) bool {
	switch strings.ToLower(name) {
	case "main", "master", "develop", "development", "dev", "trunk", "staging", "production", "release":
		return true
	}
	if strings.HasPrefix(strings.ToLower(name), "release/") || strings.HasPrefix(strings.ToLower(name), "release-") {
		return true
	}
	for _, pattern := range patterns {
		if pattern == "" {
			continue
		}
		match, err := filepath.Match(pattern, name)
		if err != nil || match {
			return true
		}
	}
	return false
}

// Read local refs once per repository, including branches without worktrees.
func localBranches(ctx context.Context, root string) ([]worktree, error) {
	remote, _ := treeGit(ctx, root, "config", "--get", "remote.origin.url")
	repo := githubRepo(remote)
	defaults, _ := treeGit(ctx, root, "symbolic-ref", "--quiet", "refs/remotes/origin/HEAD")
	patterns, err := treeGit(ctx, root, "config", "--get-all", "orbit.protectedBranch")
	if err != nil {
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
			return nil, err
		}
	}
	format := "%(refname:lstrip=2)%00%(objectname)%00%(committerdate:unix)%00%(upstream)%00%(upstream:track,nobracket)%00%(worktreepath)%00"
	raw, err := treeGit(ctx, root, "for-each-ref", "--format="+format, "refs/heads/")
	if err != nil {
		return nil, err
	}
	var branches []worktree
	for raw != "" {
		var f [6]string
		for i := range f {
			var ok bool
			f[i], raw, ok = strings.Cut(raw, "\x00")
			if !ok {
				return nil, fmt.Errorf("incomplete branch record")
			}
		}
		raw = strings.TrimPrefix(raw, "\n")
		t := worktree{root: root, repo: repo, branch: f[0], head: f[1], branchOnly: true}
		t.committed, _ = strconv.ParseInt(f[2], 10, 64)
		t.upstream = strings.TrimPrefix(f[3], "refs/remotes/")
		t.orphan = f[4] == "gone"
		if strings.HasPrefix(f[4], "ahead ") {
			fmt.Sscanf(f[4], "ahead %d", &t.ahead)
		}
		t.checkedPath = f[5]
		t.protected = defaults == "refs/remotes/origin/"+t.branch || protectedBranch(t.branch, strings.Split(patterns, "\n"))
		if safe(root) != root || safe(t.branch) != t.branch {
			t.blocked = "Unsupported path"
		}
		branches = append(branches, t)
	}
	// A missing upstream alone says nothing about the tip. Only report a
	// local-only commit when it is absent from all fetched remote histories.
	refs, _ := treeGit(ctx, root, "for-each-ref", "--count=1", "--format=%(refname)", "refs/remotes/")
	if refs != "" {
		if raw, err := treeGit(ctx, root, "rev-list", "--max-count=50000", "--branches", "--not", "--remotes"); err == nil {
			only := map[string]bool{}
			for _, oid := range strings.Fields(raw) {
				only[oid] = true
			}
			for i := range branches {
				branches[i].localOnly = only[branches[i].head]
			}
		}
	}
	return branches, nil
}

type treePRs struct {
	PageInfo pageInfo
	Nodes    []struct {
		Number                                      int
		State, HeadRefName, HeadRefOid, BaseRefName string
		HeadRepository                              ghName
		MergeCommit                                 struct{ Oid string }
	}
}

func (t *worktree) applyPRs(defaultBranch string, prs treePRs) {
	t.merged, t.open, t.base, t.verified, t.verification = 0, 0, "", false, ""
	t.mergeOID, t.matchedChanges = "", false
	t.protected = t.protected || defaultBranch == t.branch
	if defaultBranch == "" || prs.PageInfo.HasNextPage || prs.Nodes == nil {
		t.verification = "Incomplete GitHub history"
		return
	}
	t.verified = true
	for _, pr := range prs.Nodes {
		if pr.HeadRefName != t.branch || !strings.EqualFold(pr.HeadRepository.NameWithOwner, t.repo) {
			continue
		}
		if pr.State == "OPEN" {
			t.open = pr.Number
			t.merged = 0
			t.base = ""
			return
		}
		if pr.State == "MERGED" && pr.HeadRefOid == t.head && t.merged == 0 {
			t.merged = pr.Number
			t.base = pr.BaseRefName
			t.mergeOID = pr.MergeCommit.Oid
		}
	}
}

const treeFields = "(states:[OPEN,MERGED],first:30,orderBy:{field:UPDATED_AT,direction:DESC},headRefName:$%s){pageInfo{hasNextPage} nodes{number state headRefName headRefOid baseRefName mergeCommit{oid} headRepository{nameWithOwner}}}"

// Use variables for branch names. Only fixed aliases go into the query.
func verifyBatch(ctx context.Context, do graphQuery, batch []*worktree) {
	owner, name, ok := strings.Cut(batch[0].repo, "/")
	if !ok || do == nil {
		return
	}
	vars := map[string]any{"owner": owner, "name": name}
	var params, fields strings.Builder
	for i, t := range batch {
		key := fmt.Sprintf("b%d", i)
		vars[key] = t.branch
		ref := fmt.Sprintf("r%d", i)
		vars[ref] = "refs/heads/" + t.branch
		fmt.Fprintf(&params, ",$%s:String!", ref)
		fmt.Fprintf(&fields, " %s:ref(qualifiedName:$%s){target{oid}}", ref, ref)
		fmt.Fprintf(&params, ",$%s:String!", key)
		fmt.Fprintf(&fields, " %s:pullRequests"+treeFields, key, key)
	}
	query := "query($owner:String!,$name:String!" + params.String() + "){repository(owner:$owner,name:$name){defaultBranchRef{name}" + fields.String() + "}}"
	var data struct{ Repository map[string]json.RawMessage }
	if do(ctx, query, vars, &data) != nil {
		for _, t := range batch {
			t.verification = "GitHub unavailable"
		}
		return
	}
	var def struct{ Name string }
	json.Unmarshal(data.Repository["defaultBranchRef"], &def)
	for i, t := range batch {
		var prs treePRs
		if json.Unmarshal(data.Repository[fmt.Sprintf("b%d", i)], &prs) != nil {
			t.verification = "Missing GitHub result"
			continue
		}
		t.applyPRs(def.Name, prs)
		var ref struct{ Target struct{ Oid string } }
		if raw := data.Repository[fmt.Sprintf("r%d", i)]; raw != nil && json.Unmarshal(raw, &ref) == nil {
			if string(raw) == "null" {
				t.remoteHead = "gone"
			} else {
				t.remoteHead = ref.Target.Oid
			}
		}
	}
}

// A squash or rebase merge can match the PR but leave the local tip outside
// the target's history. File matches never authorize branch deletion.
func ancestryChecker(ctx context.Context) func(*worktree) {
	type target struct{ root, base string }
	// Each base is read once per scan, even across concurrent GitHub batches.
	var seen sync.Map
	return func(t *worktree) {
		t.integrated, t.matchedChanges = false, false
		if t.merged == 0 || t.base == "" {
			return
		}
		k := target{t.root, t.base}
		lookup, _ := seen.LoadOrStore(k, sync.OnceValue(func() map[string]bool {
			refs, err := treeGit(ctx, k.root, "for-each-ref", "--merged=refs/remotes/origin/"+k.base, "--format=%(objectname)", "refs/heads/")
			if err != nil {
				return nil
			}
			tips := map[string]bool{}
			for _, oid := range strings.Fields(refs) {
				tips[oid] = true
			}
			return tips
		}))
		t.integrated = lookup.(func() map[string]bool)()[t.head]
		t.matchedChanges = !t.integrated && t.sameMergedFiles(ctx)
	}
}

// Compare the resulting blobs and modes of every path changed by this PR.
// A match can support checkout-only cleanup. Rewritten history may contain
// unique intermediate commits, even when every resulting file is identical.
func (t worktree) sameMergedFiles(ctx context.Context) bool {
	if !t.verified || t.merged == 0 || t.mergeOID == "" || t.base == "" {
		return false
	}
	git := func(args ...string) (string, error) { return treeGit(ctx, t.root, args...) }
	if _, err := git("merge-base", "--is-ancestor", t.mergeOID, "refs/remotes/origin/"+t.base); err != nil {
		return false
	}
	fork, err := git("merge-base", t.head, t.mergeOID+"^")
	if err != nil {
		return false
	}
	changes := func(a, b string) (string, error) {
		return git("diff-tree", "--no-commit-id", "-r", "--no-renames", "--name-only", "-z", a, b, "--")
	}
	paths, err := changes(fork, t.head)
	if err != nil || paths == "" {
		return false
	}
	diff, err := changes(t.head, t.mergeOID)
	if err != nil {
		return false
	}
	different := map[string]bool{}
	for _, p := range strings.Split(diff, "\x00") {
		different[p] = true
	}
	for _, p := range strings.Split(strings.TrimSuffix(paths, "\x00"), "\x00") {
		if different[p] {
			return false
		}
	}
	return true
}

func (t worktree) needsVerification() bool { return t.repo != "" && !t.protected && t.branch != "" }

func verifyBranches(ctx context.Context, items []worktree, do graphQuery, report func(int, worktree)) {
	grouped := map[string][]int{}
	for i := range items {
		t := &items[i]
		if t.needsVerification() {
			grouped[t.repo] = append(grouped[t.repo], i)
		}
	}
	var batches [][]int
	for _, group := range grouped {
		for batch := range slices.Chunk(group, 15) {
			batches = append(batches, batch)
		}
	}
	// Hand off merged branches immediately. A slow API request must not
	// hold up Git checks for repositories that have already responded.
	merged := make(chan int, len(items))
	check := ancestryChecker(ctx)
	var workers sync.WaitGroup
	for range min(4, len(items)) {
		workers.Go(func() {
			for k := range merged {
				check(&items[k])
				if report != nil {
					report(k, items[k])
				}
			}
		})
	}
	parallel(len(batches), func(i int) {
		batch := make([]*worktree, len(batches[i]))
		for j, k := range batches[i] {
			batch[j] = &items[k]
		}
		verifyBatch(ctx, do, batch)
		for _, k := range batches[i] {
			branch := items[k]
			if branch.merged > 0 {
				branch.pendingCheck = "Ancestry…"
			}
			if report != nil {
				report(k, branch)
			}
			if branch.merged > 0 {
				merged <- k
			}
		}
	})
	close(merged)
	workers.Wait()
}

func attachBranches(items, branches []worktree) {
	type key struct{ root, branch string }
	byName := map[key]*worktree{}
	for i := range branches {
		t := &branches[i]
		byName[key{t.root, t.branch}] = t
	}
	for i := range items {
		t := &items[i]
		b := byName[key{t.root, t.branch}]
		if b == nil || b.head != t.head || b.checkedPath != t.path {
			if t.blocked == "" {
				t.blocked = "Checkout changed"
			}
			continue
		}
		ignored, dirty := t.ignored, t.dirty
		t.assessment = b.assessment
		t.ignored, t.dirty = ignored, dirty
		t.open, t.merged = b.open, b.merged
	}
}

func (t worktree) eligible() bool {
	if t.pendingCheck != "" || !t.verified || t.merged == 0 || t.protected || t.open != 0 || t.head == "" {
		return false
	}
	if t.remoteHead != "gone" && t.remoteHead != t.head {
		return false
	}
	if t.dirty || t.ahead > 0 {
		return false
	}
	if t.checkoutOnly() || t.archiveOnly() {
		return true
	}
	if !t.integrated || t.localOnly || t.blocked != "" || t.ignored != "" {
		return false
	}
	return !t.branchOnly || t.checkedPath == ""
}

func (t worktree) stale(now time.Time) bool {
	return t.committed > 0 && now.Unix()-t.committed >= 30*86400
}
