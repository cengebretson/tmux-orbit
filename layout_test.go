package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestDashboardSpacing(t *testing.T) {
	m := newModel(true)
	m.Update(tea.WindowSizeMsg{Width: 153, Height: 28})
	p := pane{id: "%3", agent: "Codex", state: "input", task: "Fix outcome replay", project: "DEMO-7 · risk-outcome-hardening", sname: "app", wname: "review", running: true, started: 820, mark: marker{updated: 993, reason: "input"}}
	other := pane{id: "%5", agent: "Claude", state: "done", sname: "app", wname: "scripts", mark: marker{updated: 996, reason: "response_ready"}}
	m.Update(snapshot{panes: []pane{p, other}})
	m.now = time.Unix(1000, 0)
	rendered := ansi.Strip(m.View().Content)
	lines := strings.Split(rendered, "\n")
	if len(lines) != 28 {
		t.Fatalf("height %d", len(lines))
	}
	for _, line := range lines {
		if lipgloss.Width(line) != 153 {
			t.Fatalf("width mismatch: %s", line)
		}
	}
	if strings.Contains(rendered, "Input required") || m.columns(m.leftWidth()).status != lipgloss.Width(m.icons.input+" Input") {
		t.Fatal("input badge did not reclaim the status column", rendered)
	}
	for _, s := range []string{"Turn duration  3m", "DEMO-7 · Risk outcome hardening", "Input", "Response ready", "╮   ╭", "7s"} {
		if !strings.Contains(rendered, s) {
			t.Errorf("missing %s", s)
		}
	}
	if strings.Count(rendered, "Fix outcome replay") != 2 || strings.Count(rendered, "7s") != 2 || strings.Contains(rendered, "%3") || strings.Contains(rendered, "Current request") {
		t.Error("inconsistent details")
	}
	if m.rowHeight() != 6 || strings.TrimSpace(strings.Split(lines[m.bodyY()+5], "│")[1]) != "" {
		t.Error("expected a gap between cards")
	}
	if t.Failed() || testing.Verbose() {
		t.Log("\n" + rendered)
	}
}
func TestCompactAndStatic(t *testing.T) {
	t.Setenv("ORBIT_PLAIN", "1")
	t.Setenv("ORBIT_STATIC", "1")
	m := newModel(true)
	m.Update(snapshot{panes: queue()})
	for _, size := range []tea.WindowSizeMsg{{Width: 32, Height: 8}, {Width: 79, Height: 22}, {Width: 80, Height: 21}, {Width: 80, Height: 22}, {Width: 100, Height: 22}, {Width: 153, Height: 28}} {
		m.Update(size)
		m.preview = true
		m.move(len(m.list) - 1)
		v := ansi.Strip(m.View().Content)
		if strings.ContainsAny(v, "󰚩󰉋") {
			t.Fatal("plain mode has private-use glyphs")
		}
		if strings.Count(v, "\n")+1 != size.Height {
			t.Fatal("wrong height", size)
		}
		for _, line := range strings.Split(v, "\n") {
			if lipgloss.Width(line) != size.Width {
				t.Fatal(size, line)
			}
		}
	}
	a := pane{running: true}
	before, _, _ := m.badge(a)
	m.Update(pulse(m.now.Add(time.Second)))
	after, _, _ := m.badge(a)
	if before != after {
		t.Fatal("static spinner changed")
	}
	m.Update(result("Acknowledged"))
	m.Update(pulse(time.Now().Add(4 * time.Second)))
	if m.notice != "" {
		t.Fatal("notice did not expire")
	}
}

func TestOrbitMotionAndUndo(t *testing.T) {
	m := dashboard()
	m.static = false
	p := m.selected().pane
	if m.pulsing(p) {
		t.Fatal("pulse started in wrong phase")
	}
	before := ansi.Strip(m.View().Content)
	m.frame = 4
	if !m.pulsing(p) || ansi.Strip(m.View().Content) == before {
		t.Fatal("missing fresh pulse or orbit motion")
	}
	m.now = m.now.Add(2 * time.Second)
	if m.pulsing(p) {
		t.Fatal("pulse persisted past twelve seconds")
	}
	stageSelected(m)
	m.now = m.queued[0].due.Add(-2 * time.Second)
	if !strings.Contains(ansi.Strip(m.View().Content), "━━━━┄┄┄┄┄┄") {
		t.Fatal("wrong undo progress")
	}
	m.static = true
	before = ansi.Strip(m.View().Content)
	m.frame = 0
	if strings.Contains(before, "┄") || !strings.Contains(before, "Undo ack (2s)") || before != ansi.Strip(m.View().Content) {
		t.Fatal("static mode changed")
	}
}

func TestOrbitEmptyAndLongDetails(t *testing.T) {
	m := dashboard()
	m.Update(snapshot{})
	empty := ansi.Strip(m.View().Content)
	if !strings.Contains(empty, "All caught up") || strings.Contains(empty, "No selection") || strings.Contains(empty, "0 snoozed") {
		t.Fatal("empty inbox should fill popup")
	}
	ps := queue()
	ps[4].mark.reason = strings.Repeat("Check 文 ", 16) + "now?"
	ps[4].path = "/" + strings.Repeat("worktree/", 18)
	m.Update(snapshot{panes: ps})
	if !strings.Contains(ansi.Strip(m.View().Content), "▎ Check") && !strings.Contains(ansi.Strip(m.View().Content), "▎  Check") {
		t.Fatal("question missing")
	}
	for _, plain := range []bool{false, true} {
		m.plain = plain
		for _, w := range []int{32, 79, 80, 94, 100, 120, 153} {
			m.Update(tea.WindowSizeMsg{Width: w, Height: 28})
			m.preview = true
			view := ansi.Strip(m.View().Content)
			if plain && strings.ContainsAny(view, "󰀪󰄬󰈈") {
				t.Fatal("private glyph in plain mode")
			}
			for _, line := range strings.Split(view, "\n") {
				if lipgloss.Width(line) != w {
					t.Fatalf("expected %d cells, got %d: %s", w, lipgloss.Width(line), line)
				}
			}
		}
	}
}

func TestSelectedCardOutline(t *testing.T) {
	m := dashboard()
	m.preview = false
	m.compact = false
	m.plain = false
	m.changeView(active)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 22})
	m.list = nil
	for _, name := range []string{"one", "two", "three", "four"} {
		m.list = append(m.list, row{kind: leaf, key: name, pane: pane{agent: "Codex", task: name, claimed: true}})
	}
	m.move(0)
	w := m.leftWidth()
	card := func(on bool) []string {
		lines := m.card(m.list[0], w, on, m.columns(w))
		for i, line := range lines {
			lines[i] = ansi.Strip(line)
			if lipgloss.Width(line) != w || strings.ContainsAny(lines[i], "▌") {
				t.Fatal("overlapping decoration or width mismatch", lines[i])
			}
		}
		return lines
	}
	selected, normal := card(true), card(false)
	if len(selected) != 5 || !strings.HasPrefix(selected[0], "╭─") || !strings.Contains(selected[0], "○ Idle") || !strings.HasPrefix(selected[1], "│ › one") || !strings.HasPrefix(normal[1], "│   one") || !strings.HasPrefix(selected[3], "╰─") || m.hitRow(3) != 0 || m.hitRow(4) != -1 || m.hitRow(5) != 1 {
		t.Fatal(selected)
	}
	m.list[0].task = strings.Repeat("界", 60)
	if lines := card(true); !strings.Contains(lines[2], "界") || m.hitRow(3) != 0 {
		t.Fatal(lines)
	}
}

func TestWorkingSpinnerWidth(t *testing.T) {
	m := newModel(false)
	m.static = false
	m.plain = false
	for i, want := range []string{"✧", "✦", "✶", "✦"} {
		m.now = time.UnixMilli(int64(i) * 200)
		label, _, _ := m.badge(pane{running: true})
		if lipgloss.Width(label) != lipgloss.Width("● Working") || label != want+" Working" {
			t.Fatal(label)
		}
	}
	m.icons = parseIcons("?\t!\tR\tD\tI\tW\ton\t#{A/2:a,b}\t")
	if m.workingGlyph() != "b" {
		t.Fatal(m.icons)
	}
	m.static = true
	if m.workingGlyph() != "W" {
		t.Fatal(m.icons)
	}
	for state, want := range map[string]string{"input": "?", "review": "R", "blocked": "!", "done": "D", "": "I"} {
		label, _, _ := m.badge(pane{state: state})
		if !strings.HasPrefix(label, want+" ") {
			t.Fatal(label)
		}
	}

}

func TestAgentRuntimeTones(t *testing.T) {
	m := newModel(false)
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 32})
	m.Update(snapshot{panes: fixture()})
	m.changeView(active)
	m.now = time.Unix(10000, 0)
	for _, tc := range []struct {
		minute      int
		stamp, tone string
	}{
		{9, "9m", muted}, {10, "10m", sapphire}, {29, "29m", sapphire}, {30, "30m", lavender}, {59, "59m", lavender}, {60, "1h", mauve},
	} {
		m.list[0].started = m.now.Unix() - int64(tc.minute*60)
		p := m.selected().pane
		_, stamp, _ := m.badge(p)
		if stamp != tc.stamp || m.ageTone(p, muted) != tc.tone {
			t.Fatal(tc, stamp)
		}
		rendered := m.render()
		if strings.ContainsAny(ansi.Strip(rendered), "▂▄▆") {
			t.Fatal("runtime blocks still visible")
		}
		pillTone := tc.tone
		if tc.minute < 10 {
			pillTone = blue
		}
		if !strings.Contains(rendered, paint(stamp+" ", pillTone, tint(blue), true)) || !strings.Contains(rendered, paint(" "+stamp+" ", tc.tone, mantle, false)) {
			t.Fatal("missing runtime tint", tc)
		}
	}
}

func TestAgentCardGaps(t *testing.T) {
	m := newModel(false)
	m.changeView(active)
	m.list = []row{
		{kind: leaf, key: "a", pane: pane{task: "Short", agent: "Codex", claimed: true}},
		{kind: leaf, key: "b", pane: pane{project: "Project", task: "Second line", running: true, agent: "Claude"}},
		{kind: leaf, key: "c", pane: pane{task: "Short", agent: "Codex", claimed: true}},
	}
	for _, height := range []int{14, 22, 40} {
		m.Update(tea.WindowSizeMsg{Width: 96, Height: height})
		m.move(len(m.list) - 1)
		slots := m.slots()
		if len(slots) == 0 || slots[len(slots)-1].index != 2 {
			t.Fatal("selection offscreen", height)
		}
		for _, s := range slots {
			lines := m.card(m.list[s.index], m.leftWidth(), false, m.columns(m.leftWidth()))
			if len(lines) != 5 || !strings.HasPrefix(ansi.Strip(lines[3]), "╰─") || strings.TrimSpace(ansi.Strip(lines[4])) != "" || m.hitRow(s.y+4) != -1 {
				t.Fatal("card spacing", s)
			}
			for y := 0; y < 4; y++ {
				if m.hitRow(s.y+y) != s.index {
					t.Fatal("missed card", s, y)
				}
			}
		}
	}
}

func TestPopupFrame(t *testing.T) {
	m := newModel(false)
	m.w, m.h, m.plain = 100, 24, false
	frame := func(tab int) []string {
		m.tab = tab
		body := make([]string, m.h-2)
		for i := range body {
			body[i] = strings.Repeat(" ", m.innerWidth())
		}
		return m.frameLines(body)
	}
	a, b := frame(workspace), frame(pulls)
	for i, line := range a {
		if lipgloss.Width(line) != m.w || ansi.Strip(line) != ansi.Strip(b[i]) {
			t.Fatal("frame geometry", i)
		}
	}
	if a[0] == b[0] || a[4] != b[4] {
		t.Fatal("only the corners should follow the active tab")
	}
	m.plain = true
	if frame(workspace)[0] != frame(pulls)[0] {
		t.Fatal("plain frame should stay neutral")
	}
}

func TestSquareMediumFrame(t *testing.T) {
	m := newModel(false)
	m.w, m.h = 100, 24
	for _, tc := range []struct{ enabled, symbols, plain, square bool }{
		{true, true, false, true},
		{false, true, false, false},
		{true, false, false, false},
		{true, true, true, false},
	} {
		m.squareFrameEnabled, m.orbitSymbols, m.plain = tc.enabled, tc.symbols, tc.plain
		body := make([]string, m.h-2)
		for i := range body {
			body[i] = strings.Repeat(" ", m.innerWidth())
		}
		lines := m.frameLines(body)
		if len(lines) != m.h {
			t.Fatal("frame height")
		}
		for i, line := range lines {
			if lipgloss.Width(line) != m.w {
				t.Fatalf("width at row %d", i)
			}
			raw := ansi.Strip(line)
			if !tc.square {
				if i == 0 && !strings.HasPrefix(raw, "╭─") {
					t.Fatal("missing fallback")
				}
				continue
			}
			want := "\ufdd6" + strings.Repeat(" ", m.w-2) + "\ufdd7"
			if i == 0 {
				want = "\ufdd0" + strings.Repeat("\ufdd4", m.w-2) + "\ufdd1"
			}
			if i == m.h-1 {
				want = "\ufdd2" + strings.Repeat("\ufdd5", m.w-2) + "\ufdd3"
			}
			if raw != want {
				t.Fatalf("wrong frame glyphs on row %d", i)
			}
		}
	}
}

func TestCardWindowNumber(t *testing.T) {
	m := dashboard()
	m.tab = active
	m.orbitSymbols = true
	r := row{pane: pane{agent: "Codex", index: "2", number: "7", wname: "orbit", sname: "tools", running: true, started: 900}, kind: leaf}
	for _, tc := range []struct {
		plain, current bool
		index, want    string
	}{
		{false, true, "2", "\U000f51dc  orbit"},
		{false, false, "2", "\U000f51d3  orbit"},
		{true, false, "2", "2 orbit"},
		{false, false, "12", "12 orbit"},
	} {
		m.plain, r.current, r.index = tc.plain, tc.current, tc.index
		for _, session := range []string{"tools", strings.Repeat("界", 40)} {
			r.sname = session
			lines := m.card(r, 48, true, listColumns{})
			footer := ansi.Strip(lines[3])
			if strings.Contains(footer, m.symbol(sessionIcon)) == m.plain || strings.Contains(footer, m.symbol("󰉋")) {
				t.Fatal("unexpected session icon", footer)
			}
			if lipgloss.Width(footer) != 48 || !strings.Contains(footer, tc.want) || !strings.Contains(footer, "1m") {
				t.Fatal(footer)
			}
		}
	}
}

func TestAgentOverflowNavigation(t *testing.T) {
	m := newModel(false)
	m.Update(tea.WindowSizeMsg{Width: 166, Height: 27})
	var ps []pane
	for _, id := range []string{"%1", "%2", "%3", "%4", "%5", "%6", "%6"} {
		ps = append(ps, pane{id: id, session: "$0", window: "@0", agent: "Codex", task: "Task " + id, claimed: true, running: id != "%6"})
	}
	m.Update(snapshot{panes: ps})
	m.changeView(active)
	check := func(want string) {
		t.Helper()
		lines := strings.Split(ansi.Strip(m.render()), "\n")
		if len(lines) != m.h || !strings.Contains(lines[m.searchY()], want) {
			t.Fatalf("want %s, got %q", want, lines[m.searchY()])
		}
		for _, hint := range m.agentHints(m.slots(), m.leftWidth()) {
			if !strings.Contains(lines[m.bodyY()+hint.y], hint.text) {
				t.Fatal("hint missing", hint)
			}
		}
	}
	check("1–3 of 6 agents ↓")
	click := func(index int) {
		t.Helper()
		hints := m.agentHints(m.slots(), m.leftWidth())
		if len(hints) <= index {
			t.Fatal("missing scroll control")
		}
		h := hints[index]
		m.Update(tea.MouseClickMsg{X: h.x + 4, Y: m.bodyY() + h.y, Button: tea.MouseLeft})
		if m.cur().index != h.target {
			t.Fatal("missed click", h)
		}
	}
	click(0)
	check("↑ 2–4 of 6 agents ↓")
	click(0)
	check("1–3 of 6 agents ↓")
	m.move(5)
	check("↑ 4–6 of 6 agents")
	m.Update(tea.PasteMsg{Content: "Task %3"})
	check("1 agent")
	if len(m.agentHints(m.slots(), m.leftWidth())) > 0 {
		t.Fatal("unexpected filtered hints")
	}
	m.Update(ctrl('u'))
	m.Update(ctrl('l'))
	check("6 agents")
	m.Update(tea.WindowSizeMsg{Width: 45, Height: 8})
	check("1–3/6 ↓")
}
