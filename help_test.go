package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestLiveSearchCompletion(t *testing.T) {
	for q, want := range map[string]string{"@co": "@codex", "#wo": "#working", "/to": "/tools", "#in": "#input", "@Co": "@Codex"} {
		m := overviewFixture()
		m.Update(tea.PasteMsg{Content: q})
		bar := ansi.Strip(m.searchBar(125))
		if !strings.Contains(bar, want) || !strings.Contains(bar, "Tab Complete") {
			t.Fatal(q, bar)
		}
		press(m, tea.KeyPressMsg{Code: tea.KeyTab})
		if m.tab != overview || m.cur().input.Value() != want {
			t.Fatal(q, m.cur().input.Value())
		}
		press(m, tea.KeyPressMsg{Code: tea.KeyTab})
		if m.tab == overview {
			t.Fatal("Tab trapped in search")
		}
	}
	m := overviewFixture()
	m.Update(tea.PasteMsg{Content: "/"})
	if options := strings.Join(m.filterSuggestions(), " "); options != "/tools /work" {
		t.Fatal(options)
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyLeft})
	if m.completion() != "" {
		t.Fatal("completed mid-query")
	}
}

func TestHelpLayoutAndNavigation(t *testing.T) {
	for _, size := range [][2]int{{32, 8}, {72, 20}, {80, 22}, {116, 26}, {153, 32}, {180, 48}} {
		m := overviewFixture()
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m.Update(tea.PasteMsg{Content: "@co"})
		key := m.selected().key
		press(m, tea.KeyPressMsg{Code: '?', Text: "?"})
		view := m.View()
		v := ansi.Strip(view.Content)
		if view.Cursor != nil || !strings.Contains(v, "Smart Search") || !strings.Contains(v, "@codex") {
			t.Fatal(size, v)
		}
		if l.Height(v) != m.h {
			t.Fatal(size, l.Height(v))
		}
		for _, line := range strings.Split(v, "\n") {
			if l.Width(line) != m.w {
				t.Fatal(size, l.Width(line), line)
			}
		}
		press(m, tea.KeyPressMsg{Code: tea.KeyEnd})
		if !strings.Contains(ansi.Strip(m.View().Content), "Alt-6") {
			t.Fatal("last shortcut unreachable", size)
		}
		press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
		if m.help || m.cur().input.Value() != "@co" || m.selected().key != key {
			t.Fatal("lost original search")
		}
	}
}
