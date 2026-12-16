package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestSearchHeader(t *testing.T) {
	m := dashboard()
	m.static = false
	m.changeView(workspace)
	m.Update(snapshot{panes: fixture()})
	v := m.View()
	if v.Cursor == nil || !v.Cursor.Blink || v.Cursor.Shape != tea.CursorBar || v.Cursor.Y != 3 || m.bodyY() != 5 {
		t.Fatal("missing native search caret")
	}
	x := v.Cursor.X
	for tab, placeholder := range placeholders {
		m.changeView(tab)
		line := ansi.Strip(strings.Split(m.View().Content, "\n")[m.searchY()])
		if !strings.Contains(line, placeholder) || strings.Contains(line, "││") {
			t.Fatal(tab, line)
		}
	}
	m.changeView(workspace)
	m.Update(tea.PasteMsg{Content: "Bui"})
	if m.completion() != "lder" || m.View().Cursor.X != x+3 {
		t.Fatal("caret must precede ghost suffix")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyLeft})
	if m.completion() != "" || m.View().Cursor.X != x+2 {
		t.Fatal("mid-query completion")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyTab})
	press(m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if m.View().Cursor.X != x+2 {
		t.Fatal("cursor position not retained")
	}
	m.Update(tea.PasteMsg{Content: "x"})
	if m.cur().input.Value() != "Buxi" {
		t.Fatal("paste at caret")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	press(m, tea.KeyPressMsg{Code: tea.KeyEnd})
	press(m, ctrl(tea.KeyRight))
	if m.cur().input.Value() != "Builder" {
		t.Fatal("completion")
	}
	m.Update(tea.MouseClickMsg{X: x + 1, Y: m.searchY(), Button: tea.MouseLeft})
	press(m, tea.KeyPressMsg{Code: tea.KeyDelete})
	if m.cur().input.Value() != "Bilder" {
		t.Fatal(m.cur().input.Value())
	}
	press(m, ctrl('u'))
	if m.View().Cursor.X != x || m.cur().input.Value() != "" {
		t.Fatal("clear")
	}
	m.Update(tea.BlurMsg{})
	if m.View().Cursor != nil {
		t.Fatal("cursor while blurred")
	}
	m.Update(tea.FocusMsg{})
	press(m, ctrl('k'))
	if c := m.View().Cursor; c == nil || c.Y <= m.searchY() {
		t.Fatal("expected cursor in palette")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
	m.static = true
	if m.View().Cursor == nil || m.View().Cursor.Blink {
		t.Fatal("static caret")
	}
}

func TestSearchHorizontalScroll(t *testing.T) {
	m := dashboard()
	for _, w := range []int{32, 65, 80, 110, 155} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 24})
		press(m, ctrl('u'))
		m.Update(tea.PasteMsg{Content: strings.Repeat("文a", 80)})
		v := m.View()
		f := m.searchField(m.innerWidth())
		if f.caret >= f.width || f.start == 0 || v.Cursor.X >= w || l.Width(strings.Split(v.Content, "\n")[v.Cursor.Y]) != w {
			t.Fatal(w, f)
		}
		press(m, tea.KeyPressMsg{Code: tea.KeyHome})
		press(m, tea.KeyPressMsg{Code: tea.KeyRight})
		if m.searchField(m.innerWidth()).caret != 2 {
			t.Fatal("wide cell")
		}
	}
}

func TestResponsiveHeaderSpacing(t *testing.T) {
	m := dashboard()
	m.changeView(overview)
	for _, tc := range []struct{ height, tabs, search, body, footerGap int }{
		{25, 1, 3, 4, 0}, {26, 1, 3, 5, 0}, {29, 1, 3, 5, 0},
		{30, 1, 3, 5, 0}, {31, 1, 3, 5, 0}, {32, 1, 3, 5, 1},
	} {
		m.Update(tea.WindowSizeMsg{Width: 170, Height: tc.height})
		v := m.View()
		lines := strings.Split(ansi.Strip(v.Content), "\n")
		if len(lines) != tc.height || !strings.Contains(lines[tc.tabs], "Overview") ||
			v.Cursor == nil || v.Cursor.Y != tc.search || !strings.Contains(lines[tc.search], "Search everything") ||
			m.bodyY() != tc.body || m.bodyHeight() != tc.height-tc.body-3-tc.footerGap {
			t.Fatalf("misaligned layout at %d rows", tc.height)
		}
		for _, y := range []int{tc.search - 1, tc.search + 1, tc.height - 4} {
			if y == 1 || y == tc.body || (y == tc.height-4 && tc.footerGap == 0) {
				continue
			}
			if strings.Trim(lines[y], " │") != "" {
				t.Fatalf("expected padding at row %d of %d", y, tc.height)
			}
		}
	}
}

func TestSearchRanksPrefixBeforeSubstring(t *testing.T) {
	for _, tab := range []int{active, overview, pending, workspace} {
		m := newModel(false)
		ps := fixture()[:2]
		for i := range ps {
			ps[i].running = true
		}
		ps[0].label = "prebuild"
		ps[1].label = "builder"
		m.Update(snapshot{panes: ps})
		m.changeView(tab)
		m.cur().input.SetValue("buil")
		m.filterSearch()
		if m.selected().id != "%2" {
			t.Errorf("tab %d selected %q before builder", tab, m.selected().label)
		}
	}
}

func TestCompoundSearchPrefersNamedSession(t *testing.T) {
	ps := fixture()[1:]
	for i := range ps {
		ps[i].path = "/workspace"
		ps[i].task = "UniqueTask"
		ps[i].panes = 2
	}
	ps[0].sname = "other"
	m := newModel(false)
	m.Update(snapshot{panes: ps})
	m.cur().input.SetValue("workUniqueTask")
	m.filterSearch()
	if r := m.selected(); r.sname != "work" {
		t.Errorf("selected %s", r.sname)
	}
}

func TestSearchResultsAndHighlightsAcrossViews(t *testing.T) {
	for _, tab := range []int{workspace, overview, active, pending, snoozed, recent} {
		t.Run(tabs[tab], func(t *testing.T) {
			p := pane{id: "%1", session: "$1", window: "@1", sname: "Tools", wname: "Login", task: "Check Login", claimed: true, agent: "Codex", state: "blocked", events: []event{{kind: "done", label: "Task completed", at: 990, count: 1}}}
			state := "Blocked"
			if tab == snoozed {
				p.mark.until = 2000
				state = "Snoozed"
			}
			if tab == recent {
				state = "done"
			}
			other := p
			other.id, other.session, other.wname, other.task = "%2", "$2", "Else", "Setup"
			m := dashboard()
			m.Update(snapshot{panes: []pane{other, p}})
			m.changeView(tab)
			prefix := "@co /tools #" + strings.ToLower(state) + " "
			for _, tc := range []struct {
				q    string
				want bool
			}{
				{"test", false}, {"~test", false}, {"lgn", false}, {"~lgn", true}, {"LOGIN check", true},
				{prefix + "login", true}, {prefix + "~lgn", true}, {prefix + "login missing", false}, {"@claude ~lgn", false},
			} {
				m.cur().input.SetValue(tc.q)
				m.filterSearch()
				if (len(m.list) > 0) != tc.want {
					t.Fatalf("query %q: %d rows", tc.q, len(m.list))
				}
				for _, r := range m.list {
					if r.id != p.id {
						t.Fatalf("%q leaked %s", tc.q, r.id)
					}
				}
			}
			m.cur().input.SetValue(prefix + "~lgn")
			m.filterSearch()
			cols := m.columns(130)
			var result string
			for _, r := range m.list {
				switch tab {
				case workspace:
					result += m.tree(r, 130, true, cols)
				case overview:
					result += m.overviewLine(r, 130, true, cols)
				case recent:
					result += m.historyLine(r, 130, true, cols)
				default:
					result += strings.Join(m.card(r, 130, true, cols), "")
				}
			}
			for _, want := range []string{"Co", "Tools", state, "L", "g", "n"} {
				found := false
				for _, bg := range []string{surface, mantle, tint(hue(p)), tint(mauve), tint(blue)} {
					if strings.Contains(result, paint(want, peach, bg, true)) {
						found = true
					}
				}
				if !found {
					t.Errorf("missing highlight %q in %q", want, strings.TrimSpace(ansi.Strip(result)))
				}
			}
			if tab == active || tab == recent {
				nav, _ := m.navigation(150, m.counts())
				if !strings.Contains(ansi.Strip(nav), "1/2") {
					t.Error(ansi.Strip(nav))
				}
			}
		})
	}
}

func TestHistoryPreviewRespectsQueryAndCutoff(t *testing.T) {
	m := dashboard()
	m.now = time.Unix(5000, 0)
	m.historyRange = 1
	m.ps[0].events = []event{{at: 1500, kind: "done", label: "Task completed", count: 3, repeats: []int64{1400, 1300}}, {at: 1450, kind: "input", label: "Requested input"}}
	m.changeView(recent)
	m.cur().input.SetValue("#done verify")
	m.filterSearch()
	m.expandedHistory = true
	preview := ansi.Strip(strings.Join(m.details(80, 40), " "))
	if len(m.list) != 1 || m.selected().history.count != 2 || len(m.selected().history.repeats) != 1 || strings.Contains(preview, "Requested input") {
		t.Fatal(preview)
	}
	if hint := m.rowSearch(m.selected().pane).historyContext(m.selected()); hint != "#done · Verify changes" {
		t.Fatal(hint)
	}
}

func TestSearchUnicodeAndRepeatedHighlights(t *testing.T) {
	got := parseSearch("k 文").highlight("K 文 k", text, mantle, false)
	if ansi.Strip(got) != "K 文 k" {
		t.Fatal(got)
	}
	for _, s := range []string{"K", "文", "k"} {
		if !strings.Contains(got, paint(s, peach, mantle, true)) {
			t.Error(s)
		}
	}
}

func TestSuggestionsRespectTabAndHistoryLinks(t *testing.T) {
	m := dashboard()
	p := pane{id: "%1", session: "$1", sname: "tools", agent: "Claude", claimed: true, state: "blocked", events: []event{{kind: "input", at: 990}}}
	link := p
	link.sname, link.session = "work", "$2"
	m.ps = []pane{p, link, {id: "%3", session: "$3", sname: "shell"}}
	for _, tc := range []struct {
		tab     int
		q, want string
	}{
		{recent, "#input /", "/tools /work"}, {recent, "/work #", "#input"}, {active, "/", "/tools /work"},
		{pending, "#", "#blocked"}, {snoozed, "#", ""}, {workspace, "/", "/shell /tools /work"},
	} {
		m.changeView(tc.tab)
		m.cur().input.SetValue(tc.q)
		if got := strings.Join(m.filterSuggestions(), " "); got != tc.want {
			t.Errorf("%s %q got %q", tabs[tc.tab], tc.q, got)
		}
	}
}
