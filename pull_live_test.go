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
