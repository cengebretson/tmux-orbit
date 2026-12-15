package main

import (
	"strings"
	"testing"

	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestAlignedListColumns(t *testing.T) {
	m := dashboard()
	m.compact = true
	a := row{kind: window, single: true, key: "a", pane: pane{index: "2", agent: "Claude", claimed: true, wname: "開発", task: "Alpha", sname: "dev"}}
	b := row{kind: window, single: true, key: "b", pane: pane{index: "12", current: true, agent: "Codex", running: true, started: 950, wname: "scripts", task: "Beta", sname: "example"}}
	const w = 92
	check := func(x, y, first, second string) {
		t.Helper()
		x, y = ansi.Strip(x), ansi.Strip(y)
		left, _, ok := strings.Cut(x, first)
		right, _, found := strings.Cut(y, second)
		if !ok || !found || l.Width(left) != l.Width(right) || l.Width(x) != w || l.Width(y) != w {
			t.Fatalf("misaligned %q and %q\n%s\n%s", first, second, x, y)
		}
	}
	for _, plain := range []bool{true, false} {
		m.plain = plain
		m.tab = workspace
		m.compact = false
		m.list = []row{a, b}
		cols := m.columns(w)
		x, y := m.tree(a, w, true, cols), m.tree(b, w, false, cols)
		check(x, y, a.wname, b.wname)
		check(x, y, a.task, b.task)
		check(x, y, a.agent, b.agent)
		check(x, y, "Idle", "Working")
		p, q := a, b
		p.kind, q.kind = leaf, leaf
		p.section, q.section = completed, completed
		p.state, q.state = "done", "done"
		m.tab = overview
		m.list = []row{p, q}
		cols = m.columns(w)
		check(m.overviewLine(p, w, true, cols), m.overviewLine(q, w, false, cols), a.task, b.task)
		m.tab = active
		m.compact = true
		cols = m.columns(w)
		check(m.card(a, w, true, cols)[0], m.card(b, w, false, cols)[0], a.task, b.task)
		check(m.workingRow(a, w, true, cols), m.workingRow(b, w, false, cols), a.task, b.task)
	}
}
