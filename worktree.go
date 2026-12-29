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
	fileCheck time.Time
	runtimeInfo
	marker string
	assessment
	headMoved                      int64
	workerMatch                    bool
	ignoredOK, inspected           bool
	plan                           ignoredPlan
	branchOnly                     bool
	root, path, repo, branch, head string
	blocked                        string
	merged, open                   int
}
type treeState struct {
	hints                      scanHints
	worker                     *inspectionCache
	lastReceipt                cleanupReceipt
	summary                    cleanupSummary
	scanStatus                 string
	overviewSize               overviewSize
	overviewSizePending        string
	run                        *bulkRun
	stopping                   bool
	reveal                     string
	branches                   []worktree
	branchMode, unified, audit bool
	cleanupCursor              cursor
	previousPull               int
	branchCursor               cursor
	folded                     [3][len(treeGroups)]bool
	marks                      map[string]worktree
	sizes                      map[string]string
	ignoredSizes               map[string]map[string]string
	measuring                  string

	active, loading bool
	cursor          cursor
	next            time.Time
	items           []worktree
	warning         string
}
type treeUpdate struct {
	hints      scanHints
	scanStatus string
	branches   []worktree
	items      []worktree
	warning    string
	next       tea.Cmd
}

func treeGit(ctx context.Context, dir string, args ...string) (string, error) {
	return treeGitInput(ctx, dir, "", args...)
}
func treeGitInput(ctx context.Context, dir, input string, args ...string) (string, error) {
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
	cmd.Env = append(cmd.Env, "LC_ALL=C", "GIT_NO_LAZY_FETCH=1", "GIT_NO_REPLACE_OBJECTS=1")
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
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
	if log, err := treeGit(ctx, t.path, "log", "-g", "-1", "--format=%gD", "--date=unix", "HEAD"); err == nil {
		fmt.Sscanf(log, "HEAD@{%d}", &t.headMoved)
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
		t.workerMatch = !t.dirty && (strings.HasPrefix(entry, " M ") || strings.HasPrefix(entry, "?? ")) && t.workerCopy(entry[3:])
		t.dirty = true
		if strings.HasPrefix(entry, "R") || strings.HasPrefix(entry, "C") {
			i++
		}
	}
	t.ignored = strings.Join(ignored, "\x00")
	if t.dirty {
		t.blocked = "Local changes"
		return
	}
	if t.ignored != "" {
		t.blocked = "Ignored files"
		plan, ok := t.planIgnored(ctx)
		t.plan = plan
		if !ok {
			return
		}
	}
	// Status can report a clean checkout while skipping local edits.
	entries, err := treeGit(ctx, t.path, "ls-files", "-v", "-z")
	if err != nil {
		t.blocked = "Index unavailable"
		return
	}
	for entry := range strings.SplitSeq(entries, "\x00") {
		if entry != "" && entry[0] != 'H' {
			t.blocked = "Hidden index entries"
			return
		}
	}
	dir, err := treeGit(ctx, t.path, "rev-parse", "--absolute-git-dir")
	if err != nil || !filepath.IsAbs(dir) {
		t.blocked = "Git state unknown"
		return
	}
	for _, state := range []string{"rebase-merge", "rebase-apply", "MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "sequencer", "BISECT_START", "index.lock"} {
		if _, err := os.Lstat(filepath.Join(dir, state)); !os.IsNotExist(err) {
			t.blocked = "Git operation in progress"
			return
		}
	}
	for _, name := range []string{"REBASE_HEAD", "AUTO_MERGE"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
			t.marker = name + " · no operation in progress"
		}
	}
	t.inspected = true
	t.ignoredOK = t.ignored != ""
}

func (t *worktree) verify(ctx context.Context, do graphQuery) {
	t.verified, t.integrated, t.merged, t.open, t.remoteHead = false, false, 0, 0, ""
	verifyBatch(ctx, do, []*worktree{t})
	openHeads(ctx, do, t.repo).reconcile(ctx, t)
	t.checkRemoteAncestor(ctx)
	if t.needsAncestry() {
		_, err := treeGit(ctx, t.root, "merge-base", "--is-ancestor", t.head, t.ancestryTarget())
		t.integrated = err == nil
	}
}

func treeClient() graphQuery {
	return authenticatedTrees(githubToken())
}

func authenticatedTrees(token string) graphQuery {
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
	if m.trees.run != nil || m.trees.marks != nil || m.trees.loading || m.busy || m.err != nil || !m.ready || (!force && time.Now().Before(m.trees.next)) {
		return nil
	}
	m.trees.loading = true
	m.trees.scanStatus = "Discovering repositories…"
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
	plan := m.scanPlan(force)
	server, worker := m.pr.backgroundServer, m.trees.worker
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
			inspect := (*worktree).inspect
			if worker != nil && !force {
				inspect = worker.inspect
			} else if github && server != "" && !force {
				token := githubToken()
				u.hints = loadHints(hintPath(server, token), time.Now())
				inspect = dashboardInspection(branchSocket(server), token)
				for _, t := range u.items {
					if h, ok := u.hints.lookup(t); ok {
						plan.old[t.path] = t.head
						if h.Section == activeGroup {
							plan.open[checkout{t.repo, t.branch}] = true
						}
					}
				}
			}
			plan.order(u)
			client := treeClient
			if github && !force && server != "" {
				client = func() graphQuery {
					token := githubToken()
					do := authenticatedTrees(token)
					if do == nil {
						return nil
					}
					if worker != nil {
						return worker.replies.publish(token, do)
					}
					return sharedBranches(branchSocket(server), token, do)
				}
			}
			return plan.start(u, github, client, inspect)
		}
		return u
	}
}
func inTree(dir, path string) bool {
	return path != "" && (dir == path || strings.HasPrefix(dir, path+"/"))
}

func treeInUse(ctx context.Context, path string) bool {
	return paneInUse(ctx, path) || localActivity(ctx).check(ctx, path).activity != ""
}
func paneInUse(ctx context.Context, path string) bool {
	return readPanePaths(ctx).inUse(path)
}

type panePaths []string

func readPanePaths(ctx context.Context) panePaths {
	out, err := exec.CommandContext(ctx, "tmux", "list-panes", "-a", "-F", "#{pane_current_path}").Output()
	if err != nil || len(out) == 0 {
		return nil
	}
	var dirs panePaths
	for _, dir := range strings.Split(strings.TrimSuffix(string(out), "\n"), "\n") {
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil || !filepath.IsAbs(dir) {
			return nil
		}
		dirs = append(dirs, dir, resolved)
	}
	return dirs
}

func (dirs panePaths) inUse(path string) bool {
	return len(dirs) == 0 || slices.ContainsFunc(dirs, func(dir string) bool { return inTree(dir, path) })
}

// Recheck the immutable selection after confirmation. Never force removal.
// matchesReview compares the Git and GitHub identity reviewed by the user.
// The caller checks the expected checkout state for its phase.
func (b worktree) matchesReview(t worktree) bool {
	return b.verified && b.branch == t.branch && b.head == t.head && b.repo == t.repo &&
		b.remoteHead == t.remoteHead && b.base == t.base && b.mergeOID == t.mergeOID &&
		b.merged == t.merged && b.upstream == t.upstream && b.orphan == t.orphan &&
		b.defaultOID == t.defaultOID && b.integrated == t.integrated
}

func cleanTree(ctx context.Context, target worktree, branch bool, do graphQuery, inUse func(context.Context, string) bool) cleanupOutcome {
	if branch && target.checkoutOnly() {
		return skippedCleanup("Cleanup blocked · checkout only")
	}
	if !target.eligible() || do == nil {
		return skippedCleanup("Cleanup blocked · insufficient evidence")
	}
	branches, err := localBranches(ctx, target.root)
	if err != nil {
		return skippedCleanup("Cleanup blocked · repository unavailable")
	}
	for _, b := range branches {
		if b.branch != target.branch {
			continue
		}
		b.verify(ctx, do)
		if !b.matchesReview(target) || b.checkedPath != target.checkedPath {
			return skippedCleanup("Cleanup blocked · branch or merge changed")
		}
		if target.branchOnly {
			if target.archiveOnly() {
				b.matchedChanges = !b.integrated && b.sameMergedFiles(ctx)
				if !b.archiveOnly() || !b.eligible() {
					return skippedCleanup("Cleanup blocked · archive evidence changed")
				}
				return archiveBranch(ctx, b)
			}
			if !b.eligible() || !b.integrated {
				return skippedCleanup("Cleanup blocked · branch not eligible")
			}
			return deleteLocalBranch(ctx, b)
		}
		if target.checkoutOnly() && !b.integrated {
			b.matchedChanges = b.sameMergedFiles(ctx)
		}
		items, err := linkedTrees(ctx, target.root)
		if err != nil {
			return skippedCleanup("Cleanup blocked · repository unavailable")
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
			if !t.eligible() || t.headMoved != target.headMoved || t.retainLocal() != target.retainLocal() || t.integrated != target.integrated || t.plan != target.plan || t.ignored != target.ignored || t.checkoutOnly() != target.checkoutOnly() || inUse(ctx, t.path) ||
				(t.checkoutOnly() && t.ignored != "" && !t.recheckIgnored(ctx)) {
				return skippedCleanup("Cleanup blocked · checkout changed or in use")
			}
			if t.checkoutOnly() {
				ref, err := treeGit(ctx, t.path, "symbolic-ref", "--quiet", "HEAD")
				head, headErr := treeGit(ctx, t.root, "rev-parse", "--verify", "refs/heads/"+t.branch)
				if err != nil || headErr != nil || ref != "refs/heads/"+t.branch || head != t.head {
					return skippedCleanup("Cleanup blocked · retained branch changed")
				}
			}
			if _, err := treeGit(ctx, t.root, "worktree", "remove", "--", t.path); err != nil {
				return failedCleanup("Git refused worktree removal")
			}
			if branch {
				return finishBranch(ctx, target, do, false).afterRemoval()
			}
			return cleanupOutcome{state: completedAction, treeRemoved: true, message: "Removed worktree · kept local branch"}
		}
	}
	return skippedCleanup("Cleanup blocked · checkout no longer registered")
}
func deleteLocalBranch(ctx context.Context, t worktree) cleanupOutcome {
	if !t.branchOnly || !t.eligible() || !t.integrated || !t.archiveAvailable(ctx) || !t.independentBranch(ctx) {
		return skippedCleanup("Cleanup blocked · check dependent branches or Git operations")
	}
	head, err := treeGit(ctx, t.root, "rev-parse", "--verify", "refs/heads/"+t.branch)
	if err != nil || head != t.head {
		return skippedCleanup("Cleanup blocked · branch changed")
	}
	if _, err := treeGit(ctx, t.root, "branch", "-d", "--", t.branch); err != nil {
		return failedCleanup("Git kept local branch")
	}
	return cleanupOutcome{state: completedAction, branchDeleted: true, message: "Removed local branch"}
}
