package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
)

type pullConfig struct {
	provider, scope, origin, command string
	interval                         time.Duration
	drafts, reviews                  bool
	backgroundServer                 string
}
type checkout struct{ repo, branch string }
type pullData struct {
	items   []pullRequest
	paths   map[string]checkout
	stamp   time.Time
	warning string
}
type pullState struct {
	folded [len(pullGroups)]bool
	detail pullDetailState
	pullConfig
	pullData
	loading bool
	next    time.Time
}
type pullUpdate struct {
	data pullData
	next tea.Cmd
}

func configurePulls(origin string) pullConfig {
	c, _ := readPullConfig(origin)
	return c
}

// readPullConfig separates a failed tmux call from a disabled provider. The worker
// must retry the first and stop for the second.
func readPullConfig(origin string) (pullConfig, error) {
	keys := []string{"@orbit-pr-reviews", "@orbit-pr-provider", "@orbit-pr-scope", "@orbit-pr-drafts", "@orbit-pr-refresh", "@orbit-pr-command", "@orbit-background", "pid"}
	opts, err := tm("display-message", "-p", "#{"+strings.Join(keys, "}\t#{")+"}")
	fields := strings.Split(opts, "\t")
	if err != nil {
		return pullConfig{}, err
	}
	if len(fields) != len(keys) {
		return pullConfig{}, errors.New("incomplete tmux options")
	}
	values := map[string]string{}
	for i, key := range keys {
		values[key] = fields[i]
	}
	return parsePullConfig(values, origin), nil
}

func parsePullConfig(v map[string]string, origin string) pullConfig {
	c := pullConfig{
		origin: origin, provider: v["@orbit-pr-provider"], scope: v["@orbit-pr-scope"],
		drafts: v["@orbit-pr-drafts"] == "on", command: v["@orbit-pr-command"],
	}
	if c.provider == "github" && v["@orbit-background"] == "on" {
		c.backgroundServer = v["pid"]
	}
	c.reviews = c.provider == "github" && v["@orbit-pr-reviews"] != "off"
	if c.provider != "github" && c.provider != "custom" {
		return pullConfig{}
	}
	if c.scope != "all" && c.scope != "current" {
		c.scope = "workspace"
	}
	secs, _ := strconv.Atoi(v["@orbit-pr-refresh"])
	if secs < 10 || secs > 86400 {
		secs = 120
	}
	c.interval = time.Duration(secs) * time.Second
	return c
}

var repoName = regexp.MustCompile(`^[a-zA-Z0-9_-]+/[a-zA-Z0-9._-]+$`)

func githubRepo(remote string) string {
	for _, prefix := range []string{"git@github.com:", "https://github.com/", "ssh://git@github.com/", "git://github.com/"} {
		if path, ok := strings.CutPrefix(remote, prefix); ok {
			path = strings.TrimSuffix(strings.TrimSuffix(path, "/"), ".git")
			if repoName.MatchString(path) {
				return strings.ToLower(path)
			}
		}
	}
	return ""
}

func localCheckout(ctx context.Context, dir string) checkout {
	if !filepath.IsAbs(dir) {
		return checkout{}
	}
	git := func(args ...string) string {
		out, err := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	repo := githubRepo(git("config", "--get", "remote.origin.url"))
	if repo == "" {
		return checkout{}
	}
	return checkout{repo, git("symbolic-ref", "--quiet", "--short", "HEAD")}
}

func parallel(n int, fn func(int)) {
	var wg sync.WaitGroup
	jobs := make(chan int)
	for range min(n, 4) {
		wg.Go(func() {
			for i := range jobs {
				fn(i)
			}
		})
	}
	for i := range n {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

func discoverPulls(ctx context.Context, dirs []string, c pullConfig, current string) (map[string]checkout, map[string]string) {
	paths := map[string]checkout{}
	repos := map[string]string{}
	slices.Sort(dirs)
	dirs = slices.Compact(dirs)
	found := make([]checkout, len(dirs))
	parallel(len(dirs), func(i int) { found[i] = localCheckout(ctx, dirs[i]) })
	for i, co := range found {
		if co.repo == "" {
			continue
		}
		paths[dirs[i]] = co
		if c.scope == "workspace" || c.scope == "current" && dirs[i] == current {
			repos[co.repo] = dirs[i]
		}
	}
	if c.scope == "all" {
		repos[""] = ""
	}
	return paths, repos
}

// Run only the explicitly configured executable, without a shell or arguments.
func (c pullConfig) custom(ctx context.Context, repo, dir string) ([]pullRequest, error) {
	if !filepath.IsAbs(c.command) {
		return nil, fmt.Errorf("expected absolute executable")
	}
	cmd := exec.CommandContext(ctx, c.command)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "ORBIT_PR_REPO="+repo, "ORBIT_PR_SCOPE="+c.scope)
	cmd.WaitDelay = time.Second
	b, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var items []pullRequest
	if err = json.Unmarshal(b, &items); err != nil {
		return nil, err
	}
	for i := range items {
		p := &items[i]
		p.Repository = first(p.Repository, repo)
		if p.Number <= 0 || p.Title == "" || p.Repository == "" || p.URL == "" {
			return nil, fmt.Errorf("missing PR fields")
		}
	}
	return items, nil
}

type pullCache struct {
	At    time.Time
	Items []pullRequest
}

func cacheFile(token, repo string) string {
	dir, err := os.UserCacheDir()
	if err != nil || token == "" {
		return ""
	}
	key := sha256.Sum256([]byte("github.com\x00" + token + "\x00" + repo))
	return filepath.Join(dir, "tmux-orbit", "pulls-v3", fmt.Sprintf("%x.json", key))
}

func savePullCache(path string, v pullCache) { savePrivateCache(path, v) }

func savePrivateCache(path string, v any) error {
	if path == "" {
		return os.ErrInvalid
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".orbit-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(v)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (m *model) requestPulls(force bool) tea.Cmd {
	if m.pr.loading || m.pr.provider == "" || !m.ready || m.err != nil || (!force && time.Now().Before(m.pr.next)) {
		return nil
	}
	m.pr.loading = true
	c := m.pr.pullConfig
	var dirs []string
	current := ""
	for _, p := range m.ps {
		dirs = append(dirs, p.directory())
		if p.target() == c.origin {
			current = p.directory()
		}
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		paths, repos := discoverPulls(ctx, dirs, c, current)
		fail := func(s string) pullUpdate { return pullUpdate{data: pullData{warning: s, paths: paths}} }
		if ctx.Err() != nil {
			return fail("Repository discovery timed out")
		}
		if len(repos) == 0 {
			return fail("No GitHub origin in " + c.scope)
		}
		var fetch pullProvider = c.custom
		token := ""
		if c.provider == "github" {
			token = githubToken()
			if token == "" {
				return fail("Sign in with gh auth login")
			}
			var err error
			fetch, err = githubProvider(token)
			if err != nil {
				return fail("Check GitHub configuration")
			}
		}
		return preparePulls(c, repos, paths, fetch, token, force)
	}
}

func preparePulls(c pullConfig, repos map[string]string, paths map[string]checkout, fetch pullProvider, token string, force bool) pullUpdate {
	var names []string
	for name := range repos {
		names = append(names, name)
		if c.reviews {
			names = append(names, reviewPrefix+name)
		}
	}
	slices.Sort(names)
	cached := make([]pullCache, len(names))
	var due []int
	for i, name := range names {
		if b, err := os.ReadFile(cacheFile(token, name)); err == nil {
			var v pullCache
			if json.Unmarshal(b, &v) == nil && time.Since(v.At) >= 0 && time.Since(v.At) < 24*time.Hour {
				cached[i] = v
			}
		}
		if force || time.Since(cached[i].At) >= c.interval {
			due = append(due, i)
		}
	}
	collect := func() pullData {
		d := pullData{paths: paths}
		for _, v := range cached {
			if v.At.IsZero() {
				continue
			}
			if d.stamp.IsZero() || v.At.Before(d.stamp) {
				d.stamp = v.At
			}
			for _, p := range v.Items {
				if c.drafts || !p.IsDraft {
					p.linkIssue()
					d.items = append(d.items, p)
				}
			}
		}
		return d
	}
	update := pullUpdate{data: collect()}
	if len(due) > 0 {
		update.next = func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			failed := make([]bool, len(due))
			parallel(len(due), func(j int) {
				i := due[j]
				name := names[i]
				items, err := fetch(ctx, name, repos[name])
				if err != nil {
					failed[j] = true
					if len(items) == 0 {
						return
					}
				}
				now := time.Now()
				if err == nil && token != "" && !cached[i].At.IsZero() {
					recordChanges(items, cached[i].Items, now)
				}
				cached[i] = pullCache{now, items}
				if err == nil {
					savePullCache(cacheFile(token, name), cached[i])
				}
			})
			d := collect()
			if slices.Contains(failed, true) {
				d.warning = "Refresh incomplete · F8 retry"
			}
			return pullUpdate{data: d}
		}
	}
	return update
}
