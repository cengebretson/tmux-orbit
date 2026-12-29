package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestPullQuery(t *testing.T) {
	calls := 0
	do := func(ctx context.Context, q string, v map[string]any, out any) error {
		if q == pullQuery {
			calls++
			if !strings.Contains(v["query"].(string), "author:@me sort:updated-desc repo:org/app") {
				t.Fatal(v)
			}
			if calls == 2 {
				if v["after"] != "next" {
					t.Fatal("cursor lost")
				}
				return json.Unmarshal([]byte(`{"search":{"issueCount":2,"nodes":[{"id":"pr8"}]}}`), out)
			}
			return json.Unmarshal([]byte(`{"search":{"issueCount":2,"pageInfo":{"hasNextPage":true,"endCursor":"next"},"nodes":[{"id":"pr7"}]}}`), out)
		}
		if q != pullNodesQuery {
			return errors.New("unexpected request")
		}
		if v["ids"].([]string)[0] == "pr8" {
			return json.Unmarshal([]byte(`{"nodes":[{"id":"pr8","state":"OPEN","number":8,"isDraft":true}]}`), out)
		}
		return json.Unmarshal([]byte(`{"nodes":[{"id":"pr7","state":"OPEN",
 "number":7,"repository":{"nameWithOwner":"org/app"},"headRefName":"branch",
 "mergeable":"CONFLICTING","reviewDecision":"APPROVED",
 "reviewThreads":{"pageInfo":{"hasNextPage":true},"nodes":[
 {"isResolved":true},{"comments":{"nodes":[{"author":{"login":"copilot-pull-request-reviewer"}}]}},{"comments":{"nodes":[{"url":"https://github.com/org/app/pull/42#discussion_r123456","author":{"login":"reviewer"}}]}}]},
 "commits":{"nodes":[{"commit":{"statusCheckRollup":{"contexts":{"checkRunCountsByState":[{"state":"SUCCESS","count":101},{"state":"QUEUED","count":1}],"statusContextCountsByState":[{"state":"ERROR","count":1}]}}}}]}
 }]}`), out)
	}
	items, err := queryPulls(context.Background(), do, "org/app")
	if err != nil || len(items) != 2 || !items[1].IsDraft {
		t.Fatal(err, len(items))
	}
	p := items[0]
	if p.DiscussionID != "123456" || !p.Incomplete || p.ReviewerThreads != 1 || p.CopilotUnresolved != 1 || p.Checks.Passed != 101 || p.Checks.Pending != 1 || p.Checks.Failed != 1 || p.group() != 0 || !p.matches("#approved #conflict #failing #threads !#draft branch") {
		t.Fatal(p)
	}
}

func TestPullCache(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	c := pullConfig{interval: time.Minute}
	repos := map[string]string{"org/app": "dir"}
	calls := 0
	fetch := func(context.Context, string, string) ([]pullRequest, error) {
		calls++
		if calls > 1 {
			return nil, errors.New("offline")
		}
		return []pullRequest{{Number: 1}, {Number: 2, IsDraft: true}}, nil
	}
	run := func(force bool) pullUpdate { return preparePulls(c, repos, nil, fetch, "test-account", force) }
	cold := run(false)
	if cold.next == nil {
		t.Fatal("no initial fetch")
	}
	first := cold.next().(pullUpdate)
	if len(first.data.items) != 1 {
		t.Fatal("draft filtering")
	}
	c.drafts = true
	hit := run(false)
	if hit.next != nil || len(hit.data.items) != 2 || calls != 1 {
		t.Fatal("cache miss")
	}
	file := cacheFile("test-account", "org/app")
	if !strings.HasPrefix(file, dir) || file == cacheFile("second", "org/app") {
		t.Fatal("cache scope")
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm()&0077 != 0 {
		t.Fatal("cache permissions")
	}
	retry := run(true).next().(pullUpdate)
	if retry.data.warning == "" || len(retry.data.items) != 2 {
		t.Fatal("lost last good snapshot")
	}
}

func TestPullDiscoveryAndJump(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "fix")
	git("remote", "add", "origin", "git@github.com:Org/App.git")
	sub := filepath.Join(dir, "child")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{"current", "workspace", "all"} {
		paths, repos := discoverPulls(context.Background(), []string{dir, dir, sub}, pullConfig{scope: scope}, sub)
		if len(paths) != 2 || len(repos) != 1 || paths[dir] != (checkout{"org/app", "fix"}) || scope == "current" && repos["org/app"] != sub {
			t.Fatal(scope, paths, repos)
		}
	}
	m := pullFixture()
	m.ps[0].path = dir
	m.pr.paths = map[string]checkout{dir: {"org/app", "fix"}}
	m.rebuild()
	if m.selected().id != "%1" {
		t.Fatal("unmatched")
	}
	cmd := m.pullAction("enter")
	git("symbolic-ref", "HEAD", "refs/heads/different")
	m.Update(cmd())
	if m.jump != "" || m.notice == "" {
		t.Fatal("jumped after branch change")
	}
	git("symbolic-ref", "HEAD", "refs/heads/fix")
	m.Update(m.pullAction("enter")())
	if m.jump != m.ps[0].target() {
		t.Fatal("wrong jump", m.jump)
	}
}

func pullFixture() *model {
	m := newModel(false)
	m.pr.pullConfig = parsePullConfig(map[string]string{"@orbit-pr-provider": "github"}, "")
	m.pr.next = time.Now().Add(time.Hour)
	m.pr.items = []pullRequest{{Number: 9, Title: "Approved", ReviewDecision: "APPROVED"}, {Number: 42, Title: "Fix retries", Repository: "org/app", Branch: "fix", ReviewerThreads: 2}, {Number: 13, Title: "Draft", IsDraft: true}}
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 34})
	m.Update(snapshot{panes: fixture()})
	m.Update(tea.KeyPressMsg{Code: '7', Mod: tea.ModAlt})
	return m
}
func TestPullTab(t *testing.T) {
	m := pullFixture()
	if m.tab != pulls || m.selected().pr.Number != 42 || m.requestPulls(false) != nil {
		t.Fatal("navigation or lazy refresh")
	}
	for _, s := range []string{"Needs attention", "Fix retries", "2 threads", "Approved", "Drafts"} {
		if !strings.Contains(ansi.Strip(m.render()), s) {
			t.Fatal(s)
		}
	}
	for _, size := range [][2]int{{32, 8}, {50, 16}, {80, 22}, {110, 28}, {140, 32}, {170, 35}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, preview := range []bool{false, true} {
			m.preview = preview
			out := m.render()
			if l.Width(out) != size[0] || l.Height(out) != size[1] {
				t.Fatalf("%v preview=%v got %dx%d", size, preview, l.Width(out), l.Height(out))
			}
		}
	}
	m.Update(tea.PasteMsg{Content: "#threads !#draft"})
	if len(m.list) != 1 {
		t.Fatal("filter")
	}
	for _, k := range "xrdngyf" {
		m.Update(tea.KeyPressMsg{Code: k, Mod: tea.ModCtrl})
	}
	if m.overlay != nil || m.terminal {
		t.Fatal("pane action in PRs")
	}
	m.Update(snapshot{standalone: true, panes: fixture()})
	if m.tab != pulls {
		t.Fatal("lost PRs without Attention")
	}
	m.switchView("tab")
	if m.tab != workspace {
		t.Fatal("wrong standalone order")
	}
	m.switchView("tab")
	if m.tab != pulls {
		t.Fatal("missing tab")
	}
}

func TestPullIssueLink(t *testing.T) {
	t.Setenv("PR_REPORT_JIRA_SITE", "example.invalid")
	for _, tc := range []struct{ template, branch, title, want string }{
		{"", "feature/demo-23-test", "TASK-111", "https://example.invalid/browse/DEMO-23"},
		{"https://tracker.invalid/view/{key}", "main", "[TEST-22] change", "https://tracker.invalid/view/TEST-22"},
		{"", "feature/no-id", "Nothing", ""},
		{"http://tracker.invalid/{key}", "DEMO-1", "", ""},
		{"https://tracker.invalid/", "DEMO-2", "", ""},
	} {
		t.Setenv("ORBIT_JIRA_URL_TEMPLATE", tc.template)
		p := pullRequest{Branch: tc.branch, Title: tc.title}
		p.linkIssue()
		if p.Jira.URL != tc.want {
			t.Fatal(p.Jira.URL)
		}
	}
}

func TestPullPrefetchAndSelection(t *testing.T) {
	m := newModel(false)
	m.pr.pullConfig = parsePullConfig(map[string]string{"@orbit-pr-provider": "github"}, "")
	m.Update(snapshot{panes: fixture()})
	if !m.pr.loading || m.tab != workspace || m.requestPulls(false) != nil {
		t.Fatal("prefetch must start exactly once")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	key := m.selected().key
	if key == "" || key == m.list[0].key {
		t.Fatal("navigation blocked")
	}
	m.Update(pullUpdate{data: pullData{stamp: time.Now(), items: []pullRequest{{Number: 2}, {Number: 3}}}})
	if m.selected().key != key || m.tab != workspace {
		t.Fatal("background fetch moved focus")
	}
	m.preview = true
	m.Update(tea.KeyPressMsg{Code: '7', Mod: tea.ModAlt})
	old := m.pr.detail.pending
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if old == nil || old == m.pr.detail.pending {
		t.Fatal("expected preview change")
	}
	m.Update(pullDetailResult{job: old, detail: pullDetail{author: "obsolete"}})
	if strings.Contains(m.render(), "obsolete") || len(m.pr.detail.cache) != 0 {
		t.Fatal("late result")
	}
	m.stopPullDetail()
}

func TestPullComparison(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=Example", "GIT_AUTHOR_EMAIL=test@example.invalid", "GIT_COMMITTER_NAME=Example", "GIT_COMMITTER_EMAIL=test@example.invalid")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatal(string(out), err)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	git("commit", "--allow-empty", "-qm", "base")
	git("switch", "-qc", "demo")
	if err := os.WriteFile(filepath.Join(dir, "changed file"), []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "changed file")
	git("commit", "-qm", "example subject")
	head := git("rev-parse", "HEAD")
	git("switch", "-q", "main")
	git("commit", "--allow-empty", "-qm", "advance")
	base := git("rev-parse", "HEAD")
	git("switch", "-q", "demo")
	p := pullRequest{Number: 1, Branch: "demo", Base: "main", BaseOID: base, HeadOID: head, Labels: []string{"frontend"}, URL: "https://example.invalid/pr/1"}
	d := localPullDetail(context.Background(), dir, p)
	if !d.divergence || d.ahead != 1 || d.behind != 1 || d.worktree == "" || d.author != "Example" || len(d.files) != 1 || d.files[0] != "changed file" || len(d.commits) != 1 {
		t.Fatal(d)
	}
	m := newModel(false)
	r := row{key: "test", pr: &p}
	m.pr.detail.cache = map[string]pullDetail{detailKey(r): d}
	lines := m.pullDetails(r, 64, 8)
	rendered := ansi.Strip(strings.Join(lines, "\n"))
	for _, s := range []string{"demo", "↑1 ahead", "↓1 behind", "frontend", "COMMITS AHEAD OF main", "example subject", "CHANGED FILES", "changed file"} {
		if !strings.Contains(rendered, s) {
			t.Fatal(s)
		}
	}
	for _, line := range lines {
		if l.Width(line) != 64 {
			t.Fatal(l.Width(line))
		}
	}
}

func TestPullListColumns(t *testing.T) {
	m := pullFixture()
	m.pr.items = []pullRequest{
		{Repository: "org/application", Number: 20, Title: "[APP-12] Fix search", IdleDays: 2},
		{Repository: "org/application", Number: 2276, Title: "APP-12345: [10.1] Update search", IdleDays: 11},
	}
	for i := range m.pr.items {
		p := &m.pr.items[i]
		p.linkIssue()
		p.Checks.Passed = 1
	}
	m.rebuild()
	for _, plain := range []bool{false, true} {
		m.plain = plain
		for _, w := range []int{42, 56, 77, 84, 110} {
			c := m.pullColumns(w)
			heading := m.pullHeading(0, w, c)
			if l.Width(heading) != w || !strings.Contains(ansi.Strip(heading), "org/app") {
				t.Fatal(w, heading)
			}
			var lines []string
			for i, r := range m.list {
				line := ansi.Strip(m.pullLine(r, w, i == 0, c))
				if l.Width(line) != w || strings.Contains(line, "application") || strings.Count(line, r.pr.Jira.Key) != 1 || !strings.Contains(line, "CI passed") || strings.Contains(line, m.pullAge(r.pr)) != (w >= 78) {
					t.Fatal(w, line)
				}
				lines = append(lines, line)
			}
			a, _, foundA := strings.Cut(lines[0], "Fix")
			b, _, foundB := strings.Cut(lines[1], "[10.1]")
			if w >= 56 && (!foundA || !foundB || l.Width(a) != l.Width(b)) {
				t.Fatal(lines)
			}
		}
	}
	m.pr.items[1].Repository = "other/application"
	m.rebuild()
	c := m.pullColumns(110)
	for _, r := range m.list {
		if !strings.Contains(ansi.Strip(m.pullLine(r, 110, false, c)), r.pr.Repository) {
			t.Fatal(c)
		}
	}
	for _, title := range []string{"APP-123: Fix", "APP-12", "APP-12-extra", "[APP-12]"} {
		if pullTitle(title, "APP-12") != title {
			t.Fatal(title)
		}
	}
}

func TestPullDetailsExpansion(t *testing.T) {
	m := pullFixture()
	m.Update(tea.PasteMsg{Content: "#threads"})
	r := m.selected()
	p := r.pr
	p.ReviewDecision = "REVIEW_REQUIRED"
	p.Title = "APP-123: Fix retries"
	p.Jira.Key = "APP-123"
	p.URL = "https://example.invalid/org/app/pull/42"
	p.Jira.URL = "https://jira.example.invalid/browse/APP-123"
	p.Checks.Passed = 38
	p.Checks.Pending = 12
	d := pullDetail{worktree: "/workspace/trees/fix-retries", files: []string{strings.Repeat("path/", 18) + "retry.go"}, totalFiles: 1}
	m.pr.detail.cache = map[string]pullDetail{detailKey(r): d}
	compact := ansi.Strip(m.render())
	for _, v := range []string{"Ctrl-F Expand", "38 passed · 12 pending", "fix-retries", "retry.go", "required"} {
		if !strings.Contains(compact, v) {
			t.Errorf("missing %q", v)
		}
	}
	for _, v := range []string{"View terminal", "Review    review required", "https://", d.worktree, "0 failed"} {
		if strings.Contains(compact, v) {
			t.Errorf("unexpected %q", v)
		}
	}
	toggle := tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl}
	m.Update(toggle)
	full := ansi.Strip(m.render())
	for _, v := range []string{"Esc Back", p.URL, p.Jira.URL, d.worktree, d.files[0]} {
		if !strings.Contains(full, v) {
			t.Errorf("expanded missing %q", v)
		}
	}
	if m.leftWidth() != 0 || strings.Contains(full, "^Y Mode") {
		t.Fatal("expanded layout")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.saved != nil || m.selected().key != r.key || m.cur().input.Value() != "#threads" || ansi.Strip(m.render()) != compact {
		t.Fatal("did not restore filtered preview")
	}
	m.manual, m.preview = true, false
	m.Update(toggle)
	if !m.preview || m.saved == nil {
		t.Fatal("expand from list")
	}
	m.Update(toggle)
	if m.preview || m.saved != nil {
		t.Fatal("restore list")
	}
}
