package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func projectFixture() *model {
	m := pullFixture()
	p := m.selected().pr
	p.HeadRepository = "Fork/App"
	p.ReviewDecision = "APPROVED"
	p.Jira.Key = "APP-77"
	p.Jira.Status = "In progress"
	p.Jira.URL = "https://jira.invalid/browse/APP-77"
	p.URL = "https://example.invalid/pull/42"
	p.Checks.Passed = 38
	p.Checks.Pending = 12
	m.ps[0].path = "/trees/other"
	m.ps[1].path = "/trees/demo/src"
	m.ps[1].focused = true
	m.ps[1].started = m.now.Add(-14 * time.Minute).Unix()
	m.pr.paths = map[string]checkout{m.ps[0].path: {"org/app", "fix"}, m.ps[1].path: {"fork/app", "fix"}}
	m.repo = repository{root: "demo", path: "/trees/demo", dir: m.ps[1].path, origin: "fork/app", branch: "fix", state: "Clean", linked: true}
	m.rebuild()
	return m
}

func TestProjectPreview(t *testing.T) {
	m := projectFixture()
	m.changeView(workspace)
	m.move(1)
	if m.selected().kind != window || m.panePull(m.selected()) == nil {
		t.Fatal("focused split missing")
	}
	if m.panePull(m.list[0]) != nil || m.panePull(m.list[2]) != nil {
		t.Fatal("linked a session or unrelated fork")
	}
	for _, tab := range []int{workspace, active} {
		m.changeView(tab)
		if tab == workspace {
			m.move(3)
		}
		for _, w := range []int{30, 62, 100} {
			lines := m.details(w, 18)
			for _, line := range lines {
				if l.Width(line) != w {
					t.Fatal("width", w, line)
				}
			}
		}
		out := ansi.Strip(strings.Join(m.details(64, 18), "\n"))
		for _, s := range []string{"Project", "APP-77", "In progress", "#42  Approved", "38 passed · 12 pending", "Clean · demo"} {
			if !strings.Contains(out, s) {
				t.Fatal(s, out)
			}
		}
		if strings.Contains(out, "https://") {
			t.Fatal("compact links")
		}
		m.expand(false)
		full := ansi.Strip(strings.Join(m.details(120, 18), "\n"))
		for _, s := range []string{"https://jira.invalid/browse/APP-77", "https://example.invalid/pull/42", "Fix retries"} {
			if !strings.Contains(full, s) {
				t.Fatal(s)
			}
		}
		m.restorePanel()
	}
	m.openAction("ctrl+k")
	for _, key := range []string{"pr-open", "pr-issue", "pr-reveal"} {
		found := false
		for i, opt := range m.overlay.options {
			if opt.key == key {
				found = true
				m.overlay.index = i
			}
		}
		if !found {
			t.Fatal(key)
		}
	}
	m.repo.branch = "elsewhere"
	_, cmd := m.dialogKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil || m.treeView() || m.panePull(m.selected()) != nil {
		t.Fatal("stale context")
	}
	m.repo.branch = "fix"
	m.pr.items = append(m.pr.items, m.pr.items[1])
	if m.panePull(m.selected()) != nil {
		t.Fatal("ambiguous PR")
	}
}

func TestProjectReverseAndReveal(t *testing.T) {
	m := projectFixture()
	m.ps[0].path = m.ps[1].path
	m.rebuild()
	r := m.selected()
	if r.id != "%2" || m.agentLabel(m.ps[0]) != "" {
		t.Fatal("wrong agent")
	}
	m.pr.detail.cache = map[string]pullDetail{detailKey(r): {worktree: "/trees/demo", state: "Local changes", linked: true}}
	preview := ansi.Strip(strings.Join(m.details(64, 18), "\n"))
	for _, s := range []string{"LOCAL WORKSPACE", "tools / editor", "Codex · Working · 14m", "Local changes · demo"} {
		if !strings.Contains(preview, s) {
			t.Fatal(s, preview)
		}
	}
	m.trees.cursor.input.SetValue("other")
	m.pullAction("pr-reveal")
	if !m.treeView() || !m.trees.loading {
		t.Fatal("did not start reveal")
	}
	m.Update(treeUpdate{items: []worktree{{path: "/trees/other"}, {path: "/trees/demo", branch: "fix", repo: "fork/app"}}})
	if m.selected().key != "tree:/trees/demo" || m.trees.reveal != "" {
		t.Fatal("reveal lost")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF4})
	m.Update(tea.KeyPressMsg{Code: tea.KeyF4})
	if m.selected().key != r.key {
		t.Fatal("lost PR selection")
	}
}
