package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func dashboard() *model {
	m := newModel(true)
	m.Update(tea.WindowSizeMsg{Width: 153, Height: 28})
	p := pane{id: "%1", agent: "Codex", task: "Verify changes", state: "done", path: "/work/example", mark: marker{id: "a", updated: 990, reason: "response_ready"}, events: []event{{at: 990, label: "Task completed", count: 1}}}
	q := pane{id: "%2", agent: "Claude", task: "Review tests", running: true, started: 900}
	m.Update(snapshot{panes: []pane{p, q}})
	m.repo = repository{root: "example", branch: "main"}
	m.capture = "first\nsecond\nlast"
	m.now = time.Unix(1000, 0)
	return m
}
func TestCompactTimeline(t *testing.T) {
	m := dashboard()
	view := ansi.Strip(m.View().Content)
	for _, s := range []string{"1 done", "Currently working", "Review tests", "Task completed", "Worktree  example", "Branch    main", "Ctrl-Y View terminal"} {
		if !strings.Contains(view, s) {
			t.Errorf("missing %s", s)
		}
	}
	if strings.Count(view, "Verify changes") != 2 || len(m.list) != 2 {
		t.Fatal("wrong selection or duplicate rows")
	}
	if strings.Contains(view, "last") {
		t.Fatal("unexpected terminal output in Details")
	}
	if t.Failed() || testing.Verbose() {
		t.Log("\n" + view)
	}
}
func TestMouseTargets(t *testing.T) {
	m := dashboard()
	click := func(x, y int) {
		m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	}
	_, hits := m.navigation(m.innerWidth(), m.counts())
	click(hits[active].start+4, m.tabsY())
	if m.tab != active {
		t.Fatal("tab click")
	}
	m.Update(snapshot{panes: fixture()})
	m.Update(snapshot{panes: append(fixture(), pane{id: "%9", claimed: true, agent: "Claude"})})
	click(8, m.bodyY()+m.rowHeight())
	if m.selected().id != "%9" {
		t.Fatal("second card")
	}
	m.openAction("ctrl+x")
	click(8, m.bodyY())
	if m.selected().id != "%9" {
		t.Fatal("clicked through confirmation")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
	m.capture = strings.Repeat("example\n", 50)
	m.terminal = true
	if !strings.Contains(ansi.Strip(m.View().Content), "PgUp") {
		t.Fatal("no scroll hint")
	}
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp, X: 140, Y: 14})
	if m.offset == 0 {
		t.Fatal("wheel did not scroll")
	}
}
func TestFocusModes(t *testing.T) {
	m := dashboard()
	press(m, tea.KeyPressMsg{Code: tea.KeySpace})
	if m.leftWidth() != 0 || m.terminal {
		t.Fatal("space did not expand")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
	press(m, ctrl('f'))
	if m.leftWidth() != 0 || !m.terminal {
		t.Fatal("terminal did not expand")
	}
	press(m, ctrl('f'))
	if m.leftWidth() == 0 || m.terminal {
		t.Fatal("split not restored")
	}
	m.Update(tea.KeyPressMsg{Code: '3', Mod: tea.ModAlt})
	if m.tab != active {
		t.Fatal("view shortcut")
	}
	m.Update(tea.PasteMsg{Content: "DEMO-1"})
	press(m, tea.KeyPressMsg{Code: tea.KeySpace})
	if m.cur().input.Value() != "DEMO-1 " {
		t.Fatal(m.cur().input.Value())
	}
}
func TestPinnedOrder(t *testing.T) {
	ps := fixture()
	ps[0].claimed = true
	ps[0].favorite = true
	if agents(ps)[0].id != ps[0].id {
		t.Fatal("favorite should sort first")
	}
}

func TestInboxWorkingNavigation(t *testing.T) {
	m := dashboard()
	m.ps[0].running = true
	m.ps = append(m.ps, m.ps[1])
	m.rebuild()
	if len(m.list) != 2 || !strings.Contains(ansi.Strip(m.View().Content), "0 waiting · 1 working · 1 done") {
		t.Fatal("duplicate or missing worker")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyDown})
	if m.selected().id != "%2" || m.canManageMarker() || strings.Contains(ansi.Strip(m.View().Content), "Snooze ") {
		t.Fatal("worker selection or footer")
	}
	for _, c := range m.choices() {
		switch c.key {
		case "ctrl+g", "snooze", "ctrl+o":
			t.Fatal(c)
		}
	}
	for _, k := range []tea.KeyPressMsg{ctrl('g'), ctrl('s'), ctrl('o')} {
		if press(m, k) != nil || m.notice != "" {
			t.Fatal("worker marker action")
		}
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyUp})
	if !m.canManageMarker() {
		t.Fatal("request lost")
	}
	click := func(y int) {
		m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 10, Y: y})
	}
	click(m.bodyY() + m.rowHeight())
	if m.selected().id != "%1" {
		t.Fatal("heading took focus")
	}
	click(m.bodyY() + 1 + m.rowHeight())
	if m.selected().id != "%2" {
		t.Fatal("worker click")
	}
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp, X: 10, Y: 8})
	if m.selected().id != "%1" {
		t.Fatal("wheel")
	}
	m.Update(tea.PasteMsg{Content: "Claude"})
	if len(m.list) != 1 || m.selected().id != "%2" {
		t.Fatal("worker search")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.jump != m.selected().destination() {
		t.Fatal("worker jump")
	}
}

func TestInboxScrollAndPromotion(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 153, Height: 22}, {Width: 40, Height: 8}} {
		m := dashboard()
		m.Update(size)
		ps := m.ps
		for i := 3; i < 30; i++ {
			ps = append(ps, pane{id: fmt.Sprintf("%%%d", i), running: true, agent: "Claude"})
		}
		m.Update(snapshot{panes: ps})
		for i := range m.list {
			m.move(i)
			slots := m.slots()
			if len(slots) == 0 || slots[0].index > i || slots[len(slots)-1].index < i {
				t.Fatal("selection scrolled off screen", i)
			}
		}
		id := m.selected().id
		for i := range ps {
			if ps[i].id == id {
				ps[i].state = "input"
			}
		}
		m.Update(snapshot{panes: ps})
		if m.selected().id != id || !m.canManageMarker() || m.cur().top != 0 {
			t.Fatal("lost focus on promotion")
		}
	}
}

func TestFloatingPalette(t *testing.T) {
	m := dashboard()
	press(m, ctrl('k'))
	d := m.overlay
	box := d.bounds(m.innerWidth(), m.bodyHeight())
	if !strings.Contains(ansi.Strip(m.View().Content), "Verify changes") {
		t.Fatal("palette backdrop lost the selected task")
	}
	second := box.start + 1
	if d.headings(box) {
		second++
	}
	pointer := tea.MouseMotionMsg{X: 3 + box.x + 4, Y: m.bodyY() + box.y + second}
	m.Update(pointer)
	if d.hover != 2 || d.index != 0 {
		t.Fatal("hover changed the keyboard target")
	}
	pointer.Button = tea.MouseLeft
	m.Update(tea.MouseClickMsg(pointer))
	if d.index != 1 || m.overlay != d || m.jump != "" {
		t.Fatal("click should only select")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyDown})
	if d.hover != 0 || d.index != 2 {
		t.Fatal("keyboard should take over")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.selected().id != "%1" {
		t.Fatal("palette changed underlying selection")
	}
}

func TestDetailsFrameAndScroll(t *testing.T) {
	m := dashboard()
	m.plain = false
	lines := m.details(m.panelWidth(), m.bodyHeight()-2)
	if strings.TrimSpace(ansi.Strip(lines[0])) != "" {
		t.Fatal("expected space beneath header")
	}
	m.terminal = true
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "first") || strings.Contains(view, "first") {
		t.Fatal("terminal lines should share the preview background")
	}
	m.capture = strings.Repeat("terminal output\n", 48)
	position := func() int {
		for i, line := range strings.Split(ansi.Strip(m.View().Content), "\n") {
			if strings.Contains(line, "┃") {
				return i
			}
		}
		return -1
	}
	bottom := position()
	press(m, tea.KeyPressMsg{Code: tea.KeyPgUp})
	if pos := position(); pos < 0 || pos >= bottom {
		t.Fatal("scroll thumb did not track terminal")
	}
}

func TestV2InputAndView(t *testing.T) {
	m := dashboard()
	view := m.View()
	if !view.AltScreen || view.MouseMode != tea.MouseModeAllMotion {
		t.Fatal("missing popup input modes")
	}
	m.Update(tea.KeyReleaseMsg{Code: 'g', Mod: tea.ModCtrl})
	if len(m.queued) > 0 {
		t.Fatal("key release triggered ack")
	}
	press(m, tea.KeyPressMsg{Code: 'v', Text: "V", Mod: tea.ModShift})
	m.Update(tea.PasteMsg{Content: "erify?"})
	if m.cur().input.Value() != "Verify?" || m.help {
		t.Fatal("paste interpreted as a shortcut")
	}
	press(m, ctrl('u'))
	press(m, ctrl('k'))
	m.Update(tea.MouseReleaseMsg{Button: tea.MouseLeft, X: 50, Y: 12})
	if m.overlay == nil || m.overlay.index != 0 {
		t.Fatal("release changed palette selection")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
	press(m, ctrl('r'))
	press(m, ctrl('u'))
	m.Update(tea.PasteMsg{Content: "ctrl+x"})
	if m.overlay == nil || m.overlay.input != "ctrl+x" || m.busy {
		t.Fatal("paste should edit name only")
	}
}

func TestPaletteFilter(t *testing.T) {
	m := dashboard()
	m.Update(tea.PasteMsg{Content: "Verify"})
	target := m.selected()
	press(m, ctrl('k'))
	d := m.overlay
	initial := d.bounds(m.innerWidth(), m.bodyHeight())
	for _, r := range "rnme" {
		press(m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	if len(d.options) != 1 || d.options[0].key != "ctrl+r" || d.bounds(m.innerWidth(), m.bodyHeight()) != initial {
		t.Fatal("expected a stable menu filtered to rename", d.options)
	}
	m.Update(tea.PasteMsg{Content: "???"})
	for _, key := range []rune{tea.KeyDown, tea.KeyUp, tea.KeyTab, tea.KeyEnter} {
		press(m, tea.KeyPressMsg{Code: key})
	}
	if m.overlay != d || !strings.Contains(ansi.Strip(m.View().Content), "No matches") || m.jump != "" {
		t.Fatal("empty filter ran an action")
	}
	press(m, ctrl('u'))
	if len(d.options) != len(d.all) || d.index != 0 {
		t.Fatal("filter failed to clear")
	}
	m.Update(tea.PasteMsg{Content: "killx"})
	press(m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.overlay == nil || m.overlay.key != "ctrl+x" || m.busy || !m.overlay.target.sameTarget(target) {
		t.Fatal("kill must open confirmation for original target")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.cur().input.Value() != "Verify" || !m.selected().sameTarget(target) {
		t.Fatal("palette leaked into main search")
	}
}

func TestFilteredPaletteClick(t *testing.T) {
	m := dashboard()
	press(m, ctrl('k'))
	d := m.overlay
	m.Update(tea.PasteMsg{Content: "new"})
	box := d.bounds(m.innerWidth(), m.bodyHeight())
	m.Update(tea.MouseClickMsg{X: box.x + 5, Y: m.bodyY() + box.y + box.start + 1, Button: tea.MouseLeft})
	if d.index != 1 || len(d.options) != 2 {
		t.Fatal("wrong filtered target", d.options)
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.overlay == nil || m.overlay.key != d.options[1].key || m.overlay.input != "" {
		t.Fatal("expected a fresh creation prompt")
	}
}
