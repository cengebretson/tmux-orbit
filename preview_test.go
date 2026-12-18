package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestMultilineWorktreeRoot(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\nprintf '/tmp/one\\ntwo\\ntopic\\n'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if r := inspect(1, dir)().(repository); r.branch != "topic" || r.root != "one two" {
		t.Fatal(r)
	}
}

func TestTerminalOutput(t *testing.T) {
	raw := "\x1b[31mred\nagain\x1b[0m \x1b[1;38;2;80;120;200mRGB\x1b[0m\x1b[2J\x1b]52;c;hidden\a\x1b[?25l\x07"
	got := terminalText(raw)
	if ansi.Strip(got) != "red\nagain RGB" || strings.ContainsAny(ansi.Strip(got), "\x1b\a") {
		t.Fatalf("text: %q", got)
	}
	for _, line := range strings.Split(got, "\n") {
		if !strings.Contains(line, "\x1b[31m") || !strings.HasSuffix(line, ansi.ResetStyle) {
			t.Fatalf("style isolation: %q", line)
		}
	}
	if !strings.Contains(got, "80;120;200") || strings.Contains(got, "hidden") || strings.Contains(got, "[2J") || strings.Contains(got, "?25l") {
		t.Fatalf("unexpected control: %q", got)
	}
	m := dashboard()
	m.capture = got
	m.terminal = true
	if !strings.Contains(m.View().Content, "\x1b[31mred") {
		t.Fatal("terminal lost color")
	}
	m.terminal = false
	if strings.Contains(m.View().Content, "\x1b[31mred") {
		t.Fatal("terminal leaked into Details")
	}
}

func TestLiveScroll(t *testing.T) {
	m := dashboard()
	m.terminal = true
	m.capture = strings.Repeat("line\n", 60)
	m.capturing = false
	m.frame = framesPerSecond - 1
	m.Update(pulse(m.now.Add(time.Second)))
	if !m.capturing {
		t.Fatal("no live update")
	}
	m.scroll(-2)
	m.Update(captured{gen: m.generation, text: "unexpected change"})
	if m.capture == "unexpected change" {
		t.Fatal("in-flight result moved scrollback")
	}
	m.scroll(2)
	press(m, tea.KeyPressMsg{Code: tea.KeyPgUp})
	m.Update(pulse(m.now.Add(time.Second)))
	if m.capturing || m.offset == 0 || !strings.Contains(m.View().Content, "Paused") {
		t.Fatal("scrollback did not pause")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyPgDown})
	if !m.capturing || m.offset != 0 {
		t.Fatal("did not resume")
	}
}

func TestClickSplitMap(t *testing.T) {
	m := splitWorkspace()
	m.move(1)
	x := 3 + m.leftWidth() + m.gap() + 1 + 2
	y := m.bodyY() + 1 + 1 + 1
	click := func(dx, dy int) tea.Cmd {
		return pressMap(m, x+dx, y+dy)
	}
	if click(0, 2) != nil || m.jump != "" {
		t.Fatal("border clicked")
	}
	m.Update(tea.MouseMotionMsg{X: x + 2, Y: y + 2})
	if m.hoverPane != m.ps[0].target() || m.jump != "" {
		t.Fatal("hover")
	}
	if click(2, 2) == nil || m.jump != m.ps[0].target() {
		t.Fatal("wrong map target", m.jump)
	}
	m.jump = ""
	m.move(2)
	if click(45, 6) == nil || m.jump != m.ps[2].target() {
		t.Fatal("wrong nested split", m.jump)
	}
	m.jump = ""
	m.ps[0].width -= 10
	if click(2, 2) != nil || m.jump != "" {
		t.Fatal("incomplete layout accepted clicks")
	}
	m.ps[0].width += 10
	m.terminal = true
	if click(2, 2) != nil || m.jump != "" {
		t.Fatal("clicked hidden map")
	}
}

func pressMap(m *model, x, y int) tea.Cmd {
	_, cmd := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y})
	return cmd
}

func TestInspectorOrderAndHistory(t *testing.T) {
	m := dashboard()
	p := m.ps[0]
	p.state = "input"
	p.mark.reason = "Continue?"
	p.cachedPR = "#123 · Passing"
	p.events = nil
	for _, s := range []string{"Newest", "Second", "Third", "Oldest"} {
		p.events = append(p.events, event{at: 990, label: s, count: 1})
	}
	m.Update(snapshot{panes: []pane{p}})
	m.repo = repository{root: "example", branch: "develop"}
	m.capture = "one\ntwo\nthree\nfour\nfive\nsix\nseven"
	render := func() string { return ansi.Strip(strings.Join(m.details(60, 32), "\n")) }
	v := render()
	if strings.Contains(v, "Oldest") || strings.Contains(v, "seven") {
		t.Fatal("uncollapsed history or snippet", v)
	}
	after := v
	for _, label := range []string{"Continue?", p.task, "Directory", p.path, "Git", "Worktree  example", "Branch    develop", "PR / CI   #123", "Timeline", "Ctrl-E expand", "Newest", "Second", "Third"} {
		_, rest, ok := strings.Cut(after, label)
		if !ok {
			t.Fatalf("missing or misplaced %s\n%s", label, v)
		}
		after = rest
	}
	press(m, ctrl('e'))
	if v = render(); !strings.Contains(v, "Oldest") || !strings.Contains(v, "Ctrl-E collapse") {
		t.Fatal(v)
	}
	press(m, ctrl('e'))
	m.repo = repository{}
	if v = render(); strings.Contains(v, "Oldest") || strings.Contains(v, "Git") || strings.Contains(v, "#123") || !strings.Contains(v, p.path) {
		t.Fatal(v)
	}
}

func TestInspectorBackground(t *testing.T) {
	m := dashboard()
	for tab := range tabs {
		m.changeView(tab)
		if strings.Contains(m.View().Content, "48;2;30;30;46m") {
			t.Fatalf("old panel background in %s", tabs[tab])
		}
	}
}

func TestTerminalCaptureOnDemand(t *testing.T) {
	m := dashboard()
	m.move(1) // No repository lookup on this row.
	if cmd := m.previewCmd(); cmd != nil || m.capturing {
		t.Fatal("Details started capture")
	}
	for _, key := range []rune{'y', 'f'} {
		if cmd := press(m, ctrl(key)); cmd == nil || !m.capturing || !m.terminal {
			t.Fatalf("Ctrl-%c did not capture", key)
		}
		gen := m.generation
		if key == 'f' {
			press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
		} else {
			press(m, ctrl('y'))
		}
		m.Update(captured{gen: gen, text: "late content"})
		if m.terminal || m.capturing || m.capture != "" {
			t.Fatal("capture survived return to Details")
		}
	}
}

func TestPreviewLocation(t *testing.T) {
	m := newModel(false)
	m.plain, m.orbitSymbols = false, true
	p := pane{sname: "tools", wname: "editor", index: "2", number: "5", current: true}
	for _, current := range []bool{true, false} {
		p.current = current
		want := m.icon(sessionIcon) + "tools / " + m.windowDigit("2", current) + "  editor"
		if got := m.previewLocation(p, 0); got != want {
			t.Fatalf("%q want %q", got, want)
		}
	}
	p.sname = strings.Repeat("界", 20)
	if got := m.previewLocation(p, 23); ansi.StringWidth(got) > 23 || !strings.HasSuffix(got, "editor") {
		t.Fatal(got)
	}
	p.sname = "tools"
	for _, idx := range []string{"0", "12"} {
		p.index = idx
		if got := m.previewLocation(p, 0); !strings.Contains(got, m.icon("")+idx+" editor") {
			t.Fatal(got)
		}
	}
	m.plain = true
	if got := m.previewLocation(p, 0); got != "tools / 12 editor" {
		t.Fatal(got)
	}
}

func TestLinkedPreviewLocation(t *testing.T) {
	m := projectFixture()
	m.plain, m.orbitSymbols = false, true
	r := m.selected()
	r.index = "3"
	want := m.previewLocation(r.pane, 0)
	check := func(lines []string) {
		t.Helper()
		if !strings.Contains(ansi.Strip(strings.Join(lines, "\n")), want) {
			t.Fatal("missing session and window icons")
		}
	}
	check(m.pullDetails(r, 80, 22))
	item := readyBranch(1)
	r.tree = &item
	for _, branch := range []bool{true, false} {
		item.branchOnly = branch
		check(m.treeDetails(r, 80, 22))
	}
}

func TestHistoryPreviewLocation(t *testing.T) {
	m := dashboard()
	m.plain, m.orbitSymbols = false, true
	p := m.ps[0]
	p.sname, p.wname, p.index = "tools", "editor", "2"
	m.Update(snapshot{panes: []pane{p}})
	m.changeView(recent)
	lines := ansi.Strip(strings.Join(m.details(60, 32), "\n"))
	if !strings.Contains(lines, m.previewLocation(p, 56)) || !strings.Contains(lines, "Current pane") {
		t.Fatal(lines)
	}
}
