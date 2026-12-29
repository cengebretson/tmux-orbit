package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/cli/go-gh/v2/pkg/api"
)

var issuePattern = regexp.MustCompile(`(?i)\b[A-Z][A-Z0-9]+-[0-9]+\b`)

// Resolve links after reading the cache. Site overrides stay local and can
// change without refreshing GitHub or rewriting cached metadata.
func (p *pullRequest) linkIssue() {
	if p.Jira.Key == "" {
		p.Jira.Key = strings.ToUpper(first(issuePattern.FindString(p.Branch), issuePattern.FindString(p.Title)))
	}
	if p.Jira.URL != "" || p.Jira.Key == "" {
		return
	}
	template := os.Getenv("ORBIT_JIRA_URL_TEMPLATE")
	if template == "" {
		site := strings.TrimSuffix(strings.TrimPrefix(os.Getenv("PR_REPORT_JIRA_SITE"), "https://"), "/")
		if site == "" || strings.ContainsAny(site, "/@?#") {
			return
		}
		template = "https://" + site + "/browse/{key}"
	}
	if !strings.Contains(template, "{key}") {
		return
	}
	link := strings.ReplaceAll(template, "{key}", url.PathEscape(p.Jira.Key))
	u, err := url.Parse(link)
	if err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && safe(link) == link {
		p.Jira.URL = link
	}
}

type pullCommit struct{ Hash, Subject string }
type pullDetail struct {
	worktree, author, state   string
	linked                    bool
	when                      time.Time
	ahead, behind, totalFiles int
	divergence                bool
	commits                   []pullCommit
	files                     []string
	unavailable               bool
}
type pullDetailJob struct {
	key    string
	cancel context.CancelFunc
}
type pullDetailState struct {
	pending *pullDetailJob
	cache   map[string]pullDetail
}
type pullDetailResult struct {
	job    *pullDetailJob
	detail pullDetail
}

func (m *model) stopPullDetail() {
	if job := m.pr.detail.pending; job != nil {
		job.cancel()
		m.pr.detail.pending = nil
	}
}
func detailKey(r row) string {
	if r.pr == nil {
		return ""
	}
	return strings.Join([]string{r.key, r.pr.HeadOID, r.pr.BaseOID, r.pr.Branch, r.pr.HeadRepository, r.directory()}, "\x00")
}

func (m *model) requestPullDetail() tea.Cmd {
	r := m.selected()
	if (m.tab != pulls && m.tab != overview) || m.treeView() || !m.preview || r.pr == nil {
		m.stopPullDetail()
		return nil
	}
	key := detailKey(r)
	state := &m.pr.detail
	if state.pending != nil && state.pending.key == key {
		return nil
	}
	m.stopPullDetail()
	if _, ok := state.cache[key]; ok {
		return nil
	}
	p := *r.pr
	dir := r.directory()
	if dir == "" {
		for path, co := range m.pr.paths {
			if strings.EqualFold(co.repo, p.headCheckout().repo) {
				dir = path
				break
			}
		}
	}
	github := m.pr.provider == "github"
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	job := &pullDetailJob{key, cancel}
	state.pending = job
	return func() tea.Msg {
		defer cancel()
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(130 * time.Millisecond):
		}
		d := pullDetail{}
		if dir != "" {
			d = localPullDetail(ctx, dir, p)
		}
		if !d.divergence {
			d.unavailable = true
			if github && p.NodeID != "" && ctx.Err() == nil {
				if remote, ok := remotePullDetail(ctx, p); ok {
					remote.worktree, remote.state, remote.linked = d.worktree, d.state, d.linked
					d = remote
				}
			}
		}
		return pullDetailResult{job, d}
	}
}

var commitOID = regexp.MustCompile(`^[0-9a-f]{40}$`)

// A named checkout wins. Only fall back to an unambiguous exact linked
// commit so a nearby primary checkout never masquerades as a sync branch.
func pullCheckout(out string, p pullRequest) (string, bool) {
	var match string
	count := 0
	for i, record := range strings.Split(out, "\x00\x00") {
		fields := strings.Split(record, "\x00")
		path, ok := strings.CutPrefix(fields[0], "worktree ")
		if !ok || path == "" {
			continue
		}
		for _, field := range fields[1:] {
			if field == "branch refs/heads/"+p.Branch {
				return path, i > 0
			}
			if i > 0 && validCommit(p.HeadOID) && field == "HEAD "+p.HeadOID {
				match = path
				count++
			}
		}
	}
	if count == 1 {
		return match, true
	}
	return "", false
}

// Compare the exact revisions reported by GitHub, never an unrelated HEAD
// in a nearby pane. Disable automatic downloads in partial clones.
func localPullDetail(parent context.Context, dir string, p pullRequest) pullDetail {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	git := func(args ...string) (string, bool) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(cmd.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0")
		out, err := cmd.Output()
		return string(out), err == nil
	}
	var d pullDetail
	remote, _ := git("config", "--get", "remote.origin.url")
	if p.Branch != "" && githubRepo(strings.TrimSpace(remote)) == p.headCheckout().repo {
		if out, ok := git("worktree", "list", "--porcelain", "-z"); ok {
			path, linked := pullCheckout(out, p)
			if path != "" {
				d.worktree = path
				d.linked = linked
				d.state = checkoutState(ctx, path)
			}
		}
	}
	if !commitOID.MatchString(p.HeadOID) || !commitOID.MatchString(p.BaseOID) {
		return d
	}
	cmp := p.BaseOID + "..." + p.HeadOID
	counts, ok := git("rev-list", "--left-right", "--count", cmp, "--")
	if !ok {
		return d
	}
	if n, err := fmt.Sscan(counts, &d.behind, &d.ahead); err != nil || n != 2 {
		return d
	}
	log, ok := git("log", "--no-show-signature", "-10", "--format=%h%x00%an%x00%ct%x00%s", p.BaseOID+".."+p.HeadOID, "--")
	if !ok {
		return d
	}
	diff, ok := git("diff", "--no-ext-diff", "--no-textconv", "--name-only", "-z", cmp, "--")
	if !ok {
		return d
	}
	d.divergence = true
	for _, line := range strings.Split(log, "\n") {
		parts := strings.SplitN(line, "\x00", 4)
		if len(parts) != 4 {
			continue
		}
		if len(d.commits) == 0 {
			d.author = parts[1]
			if at, err := strconv.ParseInt(parts[2], 10, 64); err == nil {
				d.when = time.Unix(at, 0)
			}
		}
		d.commits = append(d.commits, pullCommit{parts[0], parts[3]})
	}
	for _, file := range strings.Split(diff, "\x00") {
		if file == "" {
			continue
		}
		d.totalFiles++
		if len(d.files) < 30 {
			d.files = append(d.files, file)
		}
	}
	return d
}

const detailQuery = `query($id:ID!){
 node(id:$id){... on PullRequest{
 baseRefOid headRefOid changedFiles
 commits(last:10){totalCount nodes{commit{abbreviatedOid messageHeadline committedDate author{name}}}}
 files(first:30){nodes{path}}
 }}
}`

func remotePullDetail(ctx context.Context, p pullRequest) (pullDetail, bool) {
	var d pullDetail
	client, err := api.NewGraphQLClient(api.ClientOptions{Host: "github.com", Timeout: 9 * time.Second})
	if err != nil {
		return d, false
	}
	var result struct {
		Node struct {
			BaseRefOid, HeadRefOid string
			ChangedFiles           int
			Commits                struct {
				TotalCount int
				Nodes      []struct {
					Commit struct {
						AbbreviatedOid, MessageHeadline string
						CommittedDate                   time.Time
						Author                          ghName
					}
				}
			}
			Files *connection[struct{ Path string }]
		}
	}
	err = client.DoWithContext(ctx, detailQuery, map[string]any{"id": p.NodeID}, &result)
	n := result.Node
	if err != nil || n.Files == nil || p.HeadOID != n.HeadRefOid || p.BaseOID != n.BaseRefOid {
		return d, false
	}
	d.totalFiles = n.ChangedFiles
	d.ahead = n.Commits.TotalCount
	for i := len(n.Commits.Nodes) - 1; i >= 0; i-- {
		c := n.Commits.Nodes[i].Commit
		if len(d.commits) == 0 {
			d.author = c.Author.Name
			d.when = c.CommittedDate
		}
		d.commits = append(d.commits, pullCommit{c.AbbreviatedOid, c.MessageHeadline})
	}
	for _, f := range n.Files.Nodes {
		d.files = append(d.files, f.Path)
	}
	return d, true
}
