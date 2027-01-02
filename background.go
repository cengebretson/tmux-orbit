package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// Only display hints are written to the cleanup cache. No cached worktree can become
// an action target, even if a cache file is stale or edited.
type scanHint struct {
	At      time.Time
	Section overviewSection
	Label   string
}
type scanHints struct {
	At   time.Time
	Rows map[string]scanHint
}

func hintPath(server, token string) string {
	if token == "" || server == "" {
		return ""
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "tmux-orbit", "cleanup-v1", fmt.Sprintf("%x.json", sha256.Sum256([]byte(server+"\x00"+token))))
}

func hintID(t worktree) string {
	// attachBranches fills checkedPath only after discovery for linked trees.
	if !t.branchOnly {
		t.checkedPath = ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%t\x00%s\x00%s\x00%s\x00%s\x00%s\x00%s", t.branchOnly, t.root, t.repo, t.path, t.checkedPath, t.branch, t.head))))
}

func loadHints(path string, now time.Time) scanHints {
	var hints scanHints
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &hints) != nil || hints.At.After(now) || now.Sub(hints.At) > 15*time.Minute {
		return scanHints{}
	}
	for k, h := range hints.Rows {
		if h.Section < readyGroup || h.Section >= checkingGroup || h.At.After(now) || now.Sub(h.At) > 15*time.Minute || h.Label == "" || len(h.Label) > 160 || safe(h.Label) != h.Label {
			delete(hints.Rows, k)
		}
	}
	return hints
}

func (h scanHints) lookup(t worktree) (scanHint, bool) {
	if len(h.Rows) == 0 {
		return scanHint{}, false
	}
	v, ok := h.Rows[hintID(t)]
	return v, ok
}

func (m *model) cachedAssessment(t *worktree) (scanHint, bool) {
	if !m.trees.loading || (t.blocked != "Checking…" && t.pendingCheck == "") || t.dirty || t.protected || t.activity != "" || t.open != 0 || (t.blocked != "" && t.blocked != "Checking…") {
		return scanHint{}, false
	}
	return m.trees.hints.lookup(*t)
}

// Index and directory timestamps are scheduling hints, never proof of a
// clean checkout. Only existing blockers may cross into a dashboard scan.
const inspectionLimit = 10 * time.Minute

// Spread the first renewals over five worker ticks. Subsequent renewals
// use the full interval so no checkout pays a permanently higher cost.
func inspectionDue(path string, now time.Time, renewed bool) time.Time {
	if renewed {
		return now.Add(inspectionLimit)
	}
	slot := sha256.Sum256([]byte(path))[0] % 5
	return now.Add(time.Duration(slot+1) * inspectionLimit / 5)
}

type inspection struct {
	due   time.Time
	item  worktree
	at    time.Time
	dir   string
	stamp [3]time.Time
}
type inspectionCache struct {
	replies branchReplies
	mu      sync.Mutex
	rows    map[string]inspection
}

func inspectionStamp(path, dir string) (stamp [3]time.Time, ok bool) {
	if !filepath.IsAbs(dir) {
		return stamp, false
	}
	for i, name := range []string{path, filepath.Join(dir, "index"), filepath.Join(dir, "HEAD")} {
		info, err := os.Lstat(name)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return stamp, false
		}
		stamp[i] = info.ModTime()
	}
	return stamp, true
}

func (c *inspectionCache) inspect(t *worktree, ctx context.Context) {
	if t.blocked != "" {
		c.mu.Lock()
		delete(c.rows, t.path)
		c.mu.Unlock()
		return
	}
	c.mu.Lock()
	old := c.rows[t.path]
	c.mu.Unlock()
	now := time.Now()
	same := old.item.head == t.head && old.item.branch == t.branch && old.item.root == t.root && old.item.repo == t.repo && !old.at.After(now)
	if same && now.Before(old.due) && now.Sub(old.at) < inspectionLimit {
		if stamp, ok := inspectionStamp(t.path, old.dir); ok && stamp == old.stamp {
			*t = old.item
			return
		}
	}
	dir, _ := treeGit(ctx, t.path, "rev-parse", "--absolute-git-dir")
	stamp, ok := inspectionStamp(t.path, dir)
	t.inspect(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.rows, t.path)
	if ok && ctx.Err() == nil && (t.inspected || t.dirty || t.blocked == "Ignored files") {
		if c.rows == nil {
			c.rows = map[string]inspection{}
		}
		c.rows[t.path] = inspection{item: *t, at: now, dir: dir, stamp: stamp, due: inspectionDue(t.path, now, same && !old.at.IsZero())}
	}
}

func (m *model) warm() error {
	// Use the same PR provider, pagination and cache as the UI.
	pull := m.requestPulls(false)
	if pull == nil {
		return errors.New("Orbit refresh unavailable")
	}
	update := pull().(pullUpdate)
	if update.next != nil {
		update = update.next().(pullUpdate)
	}
	m.pr.pullData = update.data
	m.pr.loading = false
	token := githubToken()
	if token == "" {
		return errors.New("GitHub authentication unavailable")
	}
	m.trees.next = time.Time{}
	cmd := m.requestTrees(false)
	if cmd == nil {
		return errors.New("Orbit scan unavailable")
	}
	scan := cmd().(treeUpdate)
	for scan.next != nil {
		scan = scan.next().(treeUpdate)
	}
	m.trees.loading = false
	if scan.warning != "" {
		return errors.New(scan.warning)
	}
	m.trees.items, m.trees.branches = scan.items, scan.branches
	hints := scanHints{At: time.Now(), Rows: map[string]scanHint{}}
	seen := map[string]bool{}
	for _, list := range [][]worktree{scan.items, scan.branches} {
		for i := range list {
			t := &list[i]
			at := hints.At
			if !t.branchOnly {
				seen[t.path] = true
				if cached, ok := m.trees.worker.rows[t.path]; ok && cached.item.head == t.head && t.blocked != activePRFiles {
					at = cached.at
				}
			}
			r := m.assessedRow(t)
			hints.Rows[hintID(*t)] = scanHint{at, r.section, r.summary}
		}
	}
	for path := range m.trees.worker.rows {
		if !seen[path] || time.Since(m.trees.worker.rows[path].at) >= inspectionLimit {
			delete(m.trees.worker.rows, path)
		}
	}
	m.trees.worker.replies.publishBlockers(token, m.trees.worker.rows)
	if err := savePrivateCache(hintPath(m.pr.backgroundServer, token), hints); err != nil {
		return err
	}
	if update.data.warning != "" {
		return errors.New(update.data.warning)
	}
	return nil
}

// workerPoll is the pause between checks. workerRetries bounds consecutive tmux
// failures, so a reused process ID cannot keep an orphaned worker alive.
var workerPoll = 15 * time.Second

const workerRetries = 40

func serverAlive(server string) bool {
	pid, err := strconv.Atoi(server)
	if err != nil || pid < 1 {
		return false
	}
	err = syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func runBackground() error {
	server, err := tm("display-message", "-p", "#{pid}")
	// tmux can be slow to answer while it loads its configuration.
	for i := 0; i < 5 && errors.Is(err, context.DeadlineExceeded); i++ {
		server, err = tm("display-message", "-p", "#{pid}")
	}
	if err != nil || !ids.MatchString(server) {
		return errors.New("no tmux server")
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "tmux-orbit", "cleanup-v1")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if !checkPrivate(dir) {
		return errors.New("Orbit cleanup cache is not private")
	}
	lock, err := os.OpenFile(filepath.Join(dir, server+".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	// The dashboard and doctor briefly share this lock while checking on the worker.
	for i := 0; i < 5 && errors.Is(err, syscall.EWOULDBLOCK); i++ {
		time.Sleep(100 * time.Millisecond)
		err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	}
	if err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil
		}
		return err
	}
	m := newModel(false)
	m.trees.worker = &inspectionCache{}
	if listener := m.trees.worker.replies.listen(branchSocket(server)); listener != nil {
		defer listener.Close()
	}
	var schedule workerSchedule
	failures := 0
	// A slow or failed tmux call is temporary unless the server has gone.
	retry := func() bool {
		failures++
		if failures > workerRetries || !serverAlive(server) {
			return false
		}
		time.Sleep(workerPoll)
		return true
	}
	for {
		origin, err := tm("display-message", "-p", "#{session_id}:#{window_id}.#{pane_id}")
		var c pullConfig
		if err == nil {
			c, err = readPullConfig(origin)
		}
		if err != nil {
			if retry() {
				continue
			}
			return nil
		}
		if c.backgroundServer != server {
			return nil
		}
		now := time.Now()
		if !now.Before(schedule.last.Add(workerInterval(c.interval, 0))) {
			panes, err := tm("list-panes", "-a", "-F",
				"#{pane_id}:#{pane_current_path}:#{@agent_pane_context_updated_at}:#{@agent_pane_attention_updated_at}")
			inputs := workerInputs(c, panes)
			due := schedule.due(now, c.interval, inputs)
			if !due && m.checkoutChanged() {
				schedule = workerSchedule{}
				due = true
			}
			if err != nil || due {
				s := load()
				if s.err != nil {
					if retry() {
						continue
					}
					return s.err
				}
				m.ps, m.ready, m.pr.pullConfig, m.now = s.panes, true, c, time.Now()
				scanErr := m.warm()
				if scanErr != nil {
					fmt.Fprintln(os.Stderr, scanErr)
				}
				schedule.record(time.Now(), inputs, m.workerResults(), scanErr == nil && err == nil)
			}
		}
		failures = 0
		time.Sleep(workerPoll)
	}
}
