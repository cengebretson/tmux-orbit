package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/cli/go-gh/v2/pkg/api"
)

type worktree struct {
	assessment
	branchOnly                     bool
	root, path, repo, branch, head string
	blocked                        string
	merged, open                   int
}
type treeState struct {
	overviewSize        overviewSize
	overviewSizePending string
	progress            string
	reveal              string
	branches            []worktree
	branchMode          bool
	branchCursor        cursor
	folded              [2][len(treeGroups)]bool
	marks               map[string]worktree
	sizes               map[string]string
	ignoredSizes        map[string]map[string]string
	measuring           string

	active, loading bool
	cursor          cursor
	next            time.Time
	items           []worktree
	warning         string
}
type treeUpdate struct {
	branches []worktree
	items    []worktree
	warning  string
	next     tea.Cmd
}

func treeGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "-C", dir}, args...)...)
	// Hooks may launch tmux with a different repository or alternate index.
	cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool {
		name, _, _ := strings.Cut(v, "=")
		switch name {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_NAMESPACE":
			return true
		}
		return false
	})
	cmd.Env = append(cmd.Env, "LC_ALL=C", "GIT_NO_LAZY_FETCH=1")
	out, err := cmd.Output()
	return strings.TrimSuffix(string(out), "\n"), err
}

// The first record is always the primary checkout (or bare repository).
func linkedTrees(ctx context.Context, dir string) ([]worktree, error) {
	data, err := treeGit(ctx, dir, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}
	records := strings.Split(strings.TrimSuffix(data, "\x00\x00"), "\x00\x00")
	root := strings.TrimPrefix(strings.SplitN(records[0], "\x00", 2)[0], "worktree ")
	if !filepath.IsAbs(root) {
		return nil, fmt.Errorf("invalid main worktree")
	}
	remote, _ := treeGit(ctx, root, "config", "--get", "remote.origin.url")
	var items []worktree
	for _, record := range records[1:] {
		t := worktree{root: root, repo: githubRepo(remote)}
		for _, field := range strings.Split(record, "\x00") {
			key, value, _ := strings.Cut(field, " ")
			switch key {
			case "worktree":
				t.path = value
			case "HEAD":
				t.head = value
			case "branch":
				t.branch, _ = strings.CutPrefix(value, "refs/heads/")
			case "locked":
				t.blocked = "Locked"
			case "prunable":
				t.blocked = "Missing"
			}
		}
		if !filepath.IsAbs(t.path) || t.path == root {
			continue
		}
		if t.branch == "" || t.head == "" {
			t.blocked = "Detached"
		}
		if safe(t.path) != t.path || safe(t.root) != t.root || safe(t.branch) != t.branch {
			t.blocked = "Unsupported path"
		}
		items = append(items, t)
	}
	return items, nil
}

func (t *worktree) inspect(ctx context.Context) {
	if t.blocked != "" {
		return
	}
	status, err := treeGit(ctx, t.path, "status", "--porcelain=v1", "-z", "--untracked-files=normal", "--ignored=matching", "--ignore-submodules=none")
	if err != nil {
		t.blocked = "Git status unavailable"
		return
	}
	fields := strings.Split(status, "\x00")
	var ignored []string
	for i := 0; i < len(fields); i++ {
		entry := fields[i]
		if entry == "" {
			continue
		}
		if strings.HasPrefix(entry, "!! ") {
			ignored = append(ignored, entry[3:])
			continue
		}
		t.dirty = true
		if strings.HasPrefix(entry, "R") || strings.HasPrefix(entry, "C") {
			i++
		}
	}
	t.ignored = strings.Join(ignored, "\x00")
	if t.dirty {
		t.blocked = "Local changes"
	} else if t.ignored != "" {
		t.blocked = "Ignored files"
	}
}

func (t *worktree) verify(ctx context.Context, do graphQuery) {
	t.verified, t.integrated, t.merged, t.open, t.remoteHead = false, false, 0, 0, ""
	verifyBatch(ctx, do, []*worktree{t})
	if t.merged > 0 && t.base != "" {
		_, err := treeGit(ctx, t.root, "merge-base", "--is-ancestor", t.head, "refs/remotes/origin/"+t.base)
		t.integrated = err == nil
	}
}

func treeClient() graphQuery {
	token := githubToken()
	if token == "" {
		return nil
	}
	c, err := api.NewGraphQLClient(api.ClientOptions{Host: "github.com", AuthToken: token, Timeout: 8 * time.Second})
	if err != nil {
		return nil
	}
	return c.DoWithContext
}

func (m *model) requestTrees(force bool) tea.Cmd {
	if m.trees.marks != nil || m.trees.loading || m.busy || m.err != nil || !m.ready || (!force && time.Now().Before(m.trees.next)) {
		return nil
	}
	m.trees.loading = true
	m.trees.overviewSize = overviewSize{}
	m.trees.sizes = map[string]string{}
	m.trees.ignoredSizes = map[string]map[string]string{}
	var dirs []string
	for _, p := range m.ps {
		if m.pr.scope == "current" && p.target() != m.pr.origin {
			continue
		}
		if dir := p.directory(); filepath.IsAbs(dir) {
			dirs = append(dirs, dir)
		}
	}
	github := m.pr.provider == "github"
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		slices.Sort(dirs)
		dirs = slices.Compact(dirs)
		roots := make([]string, len(dirs))
		parallel(len(dirs), func(i int) {
			root, err := treeGit(ctx, dirs[i], "rev-parse", "--path-format=absolute", "--git-common-dir")
			if err == nil {
				roots[i] = root
			}
		})
		slices.Sort(roots)
		var u treeUpdate
		for _, root := range slices.Compact(roots) {
			if root == "" {
				continue
			}
			items, err := linkedTrees(ctx, root)
			if err != nil {
				u.warning = "Some repositories unavailable"
				continue
			}
			u.items = append(u.items, items...)
			main := root
			if len(items) > 0 {
				main = items[0].root
			} else if filepath.Base(root) == ".git" {
				main = filepath.Dir(root)
			}
			branches, err := localBranches(ctx, main)
			if err != nil {
				u.warning = "Some branches unavailable"
				continue
			}

			u.branches = append(u.branches, branches...)
		}
		if ctx.Err() != nil {
			u.warning = "Discovery timed out"
		}
		if len(u.items) > 0 || len(u.branches) > 0 {
			items, branches := slices.Clone(u.items), slices.Clone(u.branches)
			warning := u.warning
			for i := range u.items {
				if u.items[i].blocked == "" {
					u.items[i].blocked = "Checking…"
				}
			}
			u.next = func() tea.Msg {
				ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
				defer cancel()
				done := make(chan bool, 1)
				go func() {
					var do graphQuery
					if github {
						do = treeClient()
						verifyBranches(ctx, branches, do)
					}
					done <- github && do == nil
				}()
				parallel(len(items), func(i int) { items[i].inspect(ctx) })
				if <-done {
					warning = "GitHub unavailable"
				}
				if ctx.Err() != nil {
					warning = "Scan timed out"
				}
				attachBranches(items, branches)
				return treeUpdate{items: items, branches: branches, warning: warning}
			}
		}
		return u
	}
}
func inTree(dir, path string) bool {
	return path != "" && (dir == path || strings.HasPrefix(dir, path+"/"))
}

func treeInUse(ctx context.Context, path string) bool {
	out, err := exec.CommandContext(ctx, "tmux", "list-panes", "-a", "-F", "#{pane_current_path}").Output()
	if err != nil || len(out) == 0 {
		return true
	}
	for _, dir := range strings.Split(strings.TrimSuffix(string(out), "\n"), "\n") {
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil || !filepath.IsAbs(dir) || inTree(dir, path) || inTree(resolved, path) {
			return true
		}
	}
	return false
}

// Recheck the immutable selection after confirmation. Never force removal.
func cleanTree(ctx context.Context, target worktree, branch bool, do graphQuery, inUse func(context.Context, string) bool) result {
	if !target.eligible() || do == nil {
		return "Cleanup blocked · no verified merge"
	}
	branches, err := localBranches(ctx, target.root)
	if err != nil {
		return "Cleanup blocked · repository unavailable"
	}
	for _, b := range branches {
		if b.branch != target.branch {
			continue
		}
		b.verify(ctx, do)
		if b.remoteHead != target.remoteHead || b.head != target.head || b.repo != target.repo ||
			b.merged != target.merged || b.base != target.base || b.checkedPath != target.checkedPath ||
			b.upstream != target.upstream || b.orphan != target.orphan {
			return "Cleanup blocked · branch or merge changed"
		}
		if target.branchOnly {
			if !b.eligible() {
				return "Cleanup blocked · branch not eligible"
			}
			return deleteLocalBranch(ctx, b)
		}
		items, err := linkedTrees(ctx, target.root)
		if err != nil {
			return "Cleanup blocked · repository unavailable"
		}
		attachBranches(items, []worktree{b})
		for _, t := range items {
			if t.path != target.path {
				continue
			}
			if t.root != target.root || t.repo != target.repo || t.branch != target.branch || t.head != target.head {
				continue
			}
			t.inspect(ctx)
			if !t.eligible() || inUse(ctx, t.path) {
				return "Cleanup blocked · checkout changed or in use"
			}
			if _, err := treeGit(ctx, t.root, "worktree", "remove", "--", t.path); err != nil {
				return "Git refused worktree removal"
			}
			if branch {
				if deleteLocalBranch(ctx, t) != "Removed local branch" {
					return "Worktree removed · Git kept local branch"
				}
				return "Removed worktree and local branch"
			}
			return "Removed worktree · kept local branch"
		}
	}
	return "Cleanup blocked · checkout no longer registered"
}
func deleteLocalBranch(ctx context.Context, t worktree) result {
	head, err := treeGit(ctx, t.root, "rev-parse", "--verify", "refs/heads/"+t.branch)
	if err != nil || head != t.head {
		return "Cleanup blocked · branch changed"
	}
	if _, err := treeGit(ctx, t.root, "branch", "-d", "--", t.branch); err != nil {
		return "Git kept local branch"
	}
	return "Removed local branch"
}

type treeCleaned result

func removeTree(target worktree, branch bool) treeCleaned {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return treeCleaned(cleanTree(ctx, target, branch, treeClient(), treeInUse))
}
