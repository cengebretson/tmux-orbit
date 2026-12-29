package main

import (
	"context"
	"os"
	"testing"
	"time"
)

// Opt in only. Exercise the same discovery, authentication and cache path
// as a popup. Never print repository names, PR contents or credentials.
func TestLivePulls(t *testing.T) {
	if os.Getenv("ORBIT_LIVE_PRS") != "1" {
		t.Skip("requires tmux and a signed-in GitHub account")
	}
	snap := load()
	if snap.err != nil {
		t.Fatal("cannot read tmux snapshot")
	}
	for _, scope := range []string{"workspace", "all"} {
		for _, force := range []bool{true, false} {
			m := newModel(false)
			m.Update(snap)
			m.pr.pullConfig = parsePullConfig(map[string]string{"@orbit-pr-scope": scope, "@orbit-pr-provider": "github", "@orbit-pr-drafts": "on"}, "")
			m.changeView(pulls)
			clear(m.pr.folded[:]) // Count PRs, including drafts, rather than collapsed headings.
			m.preview = false
			start := time.Now()
			cmd := m.requestPulls(force)
			n := 0
			for cmd != nil {
				n++
				_, cmd = m.Update(cmd())
			}
			if m.pr.warning != "" || m.pr.loading {
				t.Fatal(scope, m.pr.warning)
			}
			if !force && n != 1 {
				t.Error("missed cache")
			}
			reviews := 0
			for _, p := range m.pr.items {
				for _, label := range p.Labels {
					if len(p.LabelColors[label]) != 6 {
						t.Fatal("missing GitHub label color")
					}
				}
				if p.ForReview {
					reviews++
				}
			}
			t.Logf("%s force=%t: %d PRs (%d review requests) in %v", scope, force, len(m.list), reviews, time.Since(start))
			if !force && scope == "workspace" && m.selected().pr != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				p := *m.selected().pr
				if _, ok := remotePullDetail(ctx, p); !ok {
					t.Error("remote preview unavailable")
				}
				m.preview = true
				cmd = m.requestPullDetail()
				if cmd == nil {
					t.Fatal("no preview")
				}
				m.Update(cmd())
				d := m.pr.detail.cache[detailKey(m.selected())]
				if d.unavailable {
					t.Fatal("no preview details")
				}
				linked := 0
				for _, r := range m.list {
					if r.pr != nil && r.pr.Jira.URL != "" {
						linked++
					}
				}
				t.Logf("local comparison=%t, commits=%d, files=%d, issue links=%d", d.divergence, len(d.commits), len(d.files), linked)
			}
		}
	}
}

// Exercise read-only discovery and classification. Never select or remove anything.
func TestLiveCleanupScan(t *testing.T) {
	if os.Getenv("ORBIT_LIVE_CLEANUP") != "1" {
		t.Skip("requires a tmux workspace and GitHub access")
	}
	snap := load()
	if snap.err != nil {
		t.Fatal("cannot read tmux snapshot")
	}
	m := newModel(false)
	m.Update(snap)
	m.pr.pullConfig = parsePullConfig(map[string]string{"@orbit-pr-provider": "github"}, "")
	m.trees.loading = false
	for _, full := range []bool{true, false} {
		checkLiveScan(t, m, full)
	}
}

func checkLiveScan(t *testing.T, m *model, full bool) {
	t.Log("Full inspection", full)
	cmd := m.requestTrees(full)
	if cmd == nil {
		t.Fatal("scan unavailable")
	}
	start := time.Now()
	scan := cmd().(treeUpdate)
	t.Log("Discovered", time.Since(start))
	updates := 0
	for scan.next != nil {
		scan = scan.next().(treeUpdate)
		updates++
		if updates == 1 {
			t.Log("First update", time.Since(start), scan.scanStatus)
		}
	}
	t.Log("Completed", updates, "updates in", time.Since(start))
	if scan.warning != "" {
		t.Fatal(scan.warning)
	}
	m.trees.loading = false
	m.trees.items, m.trees.branches = scan.items, scan.branches
	verified := 0
	for _, b := range scan.branches {
		if b.verified {
			verified++
		}
	}
	for _, branches := range []bool{false, true} {
		m.trees.branchMode = branches
		rows := m.treeRows("")
		reasons := map[string]int{}
		for _, r := range rows {
			if r.section == keepGroup {
				reason := r.summary
				if r.tree.dirty {
					reason = "local changes"
				} else if r.tree.ahead > 0 {
					reason = "ahead"
				} else if r.tree.ignored != "" {
					reason = r.tree.ignoredClass()
					if r.tree.ignoredOK {
						reason = "verified ignored files"
					}
					if r.tree.merged > 0 {
						reason += " merged"
					}
					if r.tree.matchedChanges || r.tree.integrated {
						reason += " matched"
					}
				}
				reasons[reason]++
			}
		}
		t.Log("Keep reasons", reasons)
		if !branches {
			docker := 0
			for _, v := range scan.items {
				if v.containers != "" {
					docker++
				}
				if v.activity == "Docker unavailable" && os.Getenv("ORBIT_DOCKER") == "1" {
					t.Fatal(v.activity)
				}
			}
			t.Logf("PR links %d, exact %d, ahead %d, Docker %d", m.trees.summary.prRows, m.trees.summary.exact, m.trees.summary.ahead, docker)
		}
		for _, r := range rows {
			if r.section == readyGroup && r.tree.archiveOnly() && !r.tree.archiveAvailable(context.Background()) {
				t.Fatal("archive currently blocked by worktree or repository state")
			}
			if r.section == readyGroup && (!r.tree.eligible() || r.id != "" || r.pr != nil) {
				t.Fatal("unsafe ready row")
			}
		}
		t.Logf("%s safe/review/active/keep/protected %v · archive %d · checkout-only %d · inspect %d · merged %d · matching files %d", m.treeName(), m.trees.summary.counts, len(m.treeRows("#archive")), len(m.treeRows("#checkout")), m.trees.summary.inspect, len(m.treeRows("#merged")), len(m.treeRows("#rewritten")))
	}
	if verified == 0 {
		t.Fatal("no verified branches")
	}
	t.Logf("%d verified branches", verified)
	deferred := 0
	for _, item := range scan.items {
		if item.blocked == activePRFiles {
			deferred++
			if full || item.open == 0 || item.eligible() {
				t.Fatal("invalid deferred inspection")
			}
		}
	}
	t.Log("Deferred active checkouts", deferred)
}

func TestLiveBackgroundRefresh(t *testing.T) {
	if os.Getenv("ORBIT_LIVE_BACKGROUND") != "1" {
		t.Skip("requires tmux and GitHub")
	}
	s := load()
	if s.err != nil {
		t.Fatal(s.err)
	}
	m := newModel(false)
	m.ps, m.ready = s.panes, true
	m.pr.pullConfig = configurePulls("")
	if m.pr.provider != "github" || m.pr.scope == "current" {
		t.Skip("requires workspace or all GitHub scope")
	}
	m.pr.backgroundServer = "test-" + t.Name()
	path := hintPath(m.pr.backgroundServer, githubToken())
	defer os.Remove(path)
	m.trees.worker = &inspectionCache{}
	var schedule workerSchedule
	for range 3 {
		start := time.Now()
		if err := m.warm(); err != nil {
			t.Fatal(err)
		}
		reused := 0
		for _, v := range m.trees.worker.rows {
			if v.at.Before(start) {
				reused++
			}
		}
		schedule.record(time.Now(), workerInputs(m.pr.pullConfig, ""), m.workerResults(), true)
		t.Log("Refresh", time.Since(start), "PRs", len(m.pr.items), "worktrees", len(m.trees.items), "reused", reused, "next interval", workerInterval(m.pr.interval, schedule.idle))
	}
	fresh := newModel(false)
	fresh.ps, fresh.ready, fresh.pr.pullConfig = s.panes, true, m.pr.pullConfig
	start := time.Now()
	scan := fresh.requestTrees(false)().(treeUpdate)
	fresh.trees.hints = scan.hints
	count := 0
	for i := range scan.items {
		if _, ok := fresh.cachedAssessment(&scan.items[i]); ok {
			count++
		}
	}
	t.Log("Cached worktree labels", count, "after", time.Since(start))
	if count == 0 || scan.next == nil {
		t.Fatal("missing cached labels or live scan")
	}
}
