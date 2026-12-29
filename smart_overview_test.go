package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func smartFixture() *model {
	m := overviewFixture()
	m.pr.pullConfig = parsePullConfig(map[string]string{"@orbit-pr-provider": "github"}, "")
	ready := pullRequest{Repository: "org/web", Number: 43, Title: "Keyboard controls", ReviewDecision: "APPROVED", MergeStateStatus: "CLEAN"}
	ready.Checks.Passed = 12
	failed := pullRequest{Repository: "org/web", Number: 42, Branch: "overlays", Title: "Overlay tests", URL: "https://example.invalid/pr/42"}
	failed.Checks.Failed = 2
	m.Update(pullUpdate{data: pullData{items: []pullRequest{ready, failed}, stamp: time.Now()}})
	return m
}

func TestSmartOverview(t *testing.T) {
	m := smartFixture()
	if m.selected().id != "%1" || m.totals[attention] != 2 || m.totals[completed] != 2 {
		t.Fatal("live requests must stay first")
	}
	screen := ansi.Strip(m.render())
	for _, want := range []string{"Needs you", "In progress", "Completed & ready", "2 failed", "Approved", "PR #42", "DEMO-1"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("missing %s\n%s", want, screen)
		}
	}
	m.Update(tea.PasteMsg{Content: "#failing"})
	if r := m.selected(); r.pr == nil || r.pr.Number != 42 {
		t.Fatal("filtered PR")
	}
	for _, key := range "xrngdy" {
		m.Update(ctrl(key))
	}
	if m.overlay != nil || m.terminal || len(m.queued) > 0 {
		t.Fatal("pane action on a PR")
	}
	m.Update(ctrl('f'))
	if m.saved == nil || !strings.Contains(ansi.Strip(m.render()), "Overlay tests") {
		t.Fatal("detail")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.Update(ctrl('k'))
	if m.overlay == nil {
		t.Fatal("missing palette")
	}
	for _, c := range m.overlay.all {
		if c.key == "doctor" {
			continue
		}
		if !strings.HasPrefix(c.key, "pr-") || c.key == "pr-report" {
			t.Fatal(c)
		}
	}
	m.Update(pullUpdate{data: pullData{warning: "offline"}})
	if m.overlay != nil || m.selected().pr != nil {
		t.Fatal("stale PR")
	}
}

func TestOverviewReadyRequiresEvidence(t *testing.T) {
	p := smartFixture().pr.items[0]
	if p.overviewGroup() != completed {
		t.Fatal("expected ready")
	}
	for _, change := range []func(*pullRequest){
		func(p *pullRequest) { p.Checks.Pending = 1 }, func(p *pullRequest) { p.Checks.Passed = 0 },
		func(p *pullRequest) { p.MergeStateStatus = "BLOCKED" }, func(p *pullRequest) { p.MergeStateStatus = "" },
		func(p *pullRequest) { p.Incomplete = true }, func(p *pullRequest) { p.IsDraft = true },
		func(p *pullRequest) { p.ReviewDecision = "" }, func(p *pullRequest) { p.ReviewerThreads = 1 },
	} {
		q := p
		change(&q)
		if q.overviewGroup() == completed {
			t.Fatal(q)
		}
	}
}

func TestOverviewLinkedPR(t *testing.T) {
	m := smartFixture()
	m.ps[0].path = "/demo"
	m.pr.paths = map[string]checkout{"/demo": {"org/web", "overlays"}}
	m.rebuild()
	if m.totals[attention] != 1 || !m.canManageMarker() || !strings.Contains(m.selected().summary, "2 failed") {
		t.Fatal("shared row", m.selected().summary)
	}
	if len(m.projectActions(m.selected())) == 0 {
		t.Fatal("linked action")
	}
	duplicate := m.pr.items[1]
	duplicate.Number++
	m.pr.items = append(m.pr.items, duplicate)
	m.rebuild()
	if m.totals[attention] != 3 {
		t.Fatal("ambiguous checkout")
	}
}

func TestOverviewCandidates(t *testing.T) {
	m := smartFixture()
	tree := worktree{path: t.TempDir(), head: "abc", merged: 1, assessment: assessment{verified: true, integrated: true, remoteHead: "gone"}}
	branch := tree
	branch.branchOnly = true
	branch.branch = "topic"
	branch.path = ""
	ignored := tree
	ignored.ignored = "cache"
	used := tree
	used.path = "/demo"
	m.ps[0].path = "/demo/src"
	m.Update(treeUpdate{items: []worktree{tree, used, ignored}, branches: []worktree{branch}})
	m.cur().key = "overview:cleanup"
	m.rebuild()
	c := m.selected().cleanup
	if c == nil || c.trees != 1 || c.branches != 1 {
		t.Fatalf("counts %+v", c)
	}
	m.Update(overviewSize{paths: c.paths, label: "12 MiB"})
	if !strings.Contains(ansi.Strip(m.render()), "12 MiB") {
		t.Fatal("disk usage")
	}
	for _, size := range [][2]int{{32, 8}, {64, 18}, {120, 24}, {165, 36}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, line := range strings.Split(m.render(), "\n") {
			if l.Width(line) > size[0] {
				t.Fatalf("overflow %v %s", size, ansi.Strip(line))
			}
		}
	}
	m.Update(ctrl('k'))
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.treeView() || !m.trees.branchMode || m.cur().input.Value() != "#safe" || m.trees.marks != nil || m.busy || len(m.list) != 1 {
		t.Fatal("expected filtered branches only")
	}
}

func TestOverviewProviderAndRecap(t *testing.T) {
	m := smartFixture()
	m.pr.provider = "custom"
	m.pr.next = time.Time{}
	m.recap = []row{{pane: m.ps[1], kind: leaf, section: away, key: "visit:one"}}
	m.Update(snapshot{panes: m.ps})
	m.Update(refresh(m.epoch))
	m.Update(tea.KeyPressMsg{Code: tea.KeyF8})
	if m.trees.loading || m.pr.loading || m.totals[away] != 1 || m.totals[attention] != 2 {
		t.Fatal("custom provider must stay passive with the recap and loaded PRs visible")
	}
	m.pr.provider = "github"
	m.Update(refresh(m.epoch))
	if !m.trees.loading {
		t.Fatal("missing background scan")
	}
	m.Update(treeUpdate{warning: "scan timed out"})
	if m.totals[housekeeping] != 0 || m.totals[away] != 1 {
		t.Fatal("incomplete scan changed recap")
	}
}

func TestOverviewSizeMeasurement(t *testing.T) {
	m := smartFixture()
	c := &cleanupCounts{trees: 1, paths: t.TempDir()}
	m.list = append(m.list, row{key: "overview:cleanup", section: housekeeping, cleanup: c})
	measure := m.measureOverview()
	if measure == nil || m.measureOverview() != nil {
		t.Fatal("expected one background job")
	}
	m.Update(measure())
	if m.trees.overviewSize.label == "" || m.measureOverview() != nil {
		t.Fatal("size was not cached")
	}
	c.paths += "/missing"
	m.Update(m.measureOverview()())
	if m.trees.overviewSize.label != "" {
		t.Fatal("showed stale disk usage")
	}
}

func TestOverviewCompletionLifetime(t *testing.T) {
	for _, tc := range []struct {
		reason   string
		lifetime time.Duration
	}{
		{"command_finished", time.Hour}, {"response_ready", 12 * time.Hour},
	} {
		m := smartFixture()
		m.now = time.Unix(100000, 0)
		p := fixture()[0]
		p.state = "done"
		p.mark = marker{updated: m.now.Add(-tc.lifetime + time.Second).Unix(), reason: tc.reason}
		e := event{kind: "done", reason: tc.reason, at: p.mark.updated, change: "original", label: "Task completed", count: 1}
		p.events = []event{e}
		m.ps = []pane{p}
		m.recap = []row{{pane: p, section: away, key: "recap", kind: leaf, history: e}}
		m.rebuild()
		if m.totals[completed] != 2 || m.totals[away] != 0 {
			t.Fatal("expected PR plus one completion", m.totals)
		}
		m.recap[0].history.change = "different"
		m.rebuild()
		if m.totals[away] != 1 {
			t.Fatal("distinct event hidden")
		}
		m.now = m.now.Add(time.Second)
		m.rebuild()
		if m.totals[completed] != 1 || m.totals[away] != 0 {
			t.Fatal("expiry must keep approved PR", m.totals)
		}
		p.state = ""
		p.clear = receipt{m.now.Unix(), "done", tc.reason}
		m.ps = []pane{p}
		m.rebuild()
		if m.totals[completed] != 1 || len(historyRows(m.ps, "", m.historyCutoff())) == 0 {
			t.Fatal("clear renewed completion or removed history")
		}
	}
}

func TestOverviewCompletionSessions(t *testing.T) {
	m := smartFixture()
	m.plain, m.orbitSymbols = false, true
	p := fixture()[0]
	p.state = "done"
	p.index = "2"
	p.mark = marker{updated: m.now.Unix(), reason: "response_ready"}
	p.task = "Fix navigation"
	m.ps = []pane{p}
	m.rebuild()
	if m.columns(90).multiSession {
		t.Fatal("redundant session")
	}
	q := p
	q.session, q.sname = "$2", "other"
	m.ps = append(m.ps, q)
	m.rebuild()
	if m.totals[completed] != 2 {
		t.Fatal("linked window duplicated")
	}
	q.id = "%9"
	m.ps[1] = q
	m.rebuild()
	for _, width := range []int{32, 68, 90} {
		cols := m.columns(width)
		count := 0
		for _, r := range m.list {
			if r.section != completed || r.pr != nil {
				continue
			}
			count++
			line := m.overviewLine(r, width, false, cols)
			if l.Width(line) != width || width >= 68 && !strings.Contains(ansi.Strip(line), m.icon(sessionIcon)+r.sname+" / "+m.windowDigit("2", false)+"  editor") {
				t.Fatal(width, ansi.Strip(line))
			}
		}
		if count != 2 {
			t.Fatal(count)
		}
	}
}
