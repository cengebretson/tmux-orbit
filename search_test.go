package main

import (
	"strings"
	"testing"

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
