package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func ctrl(code rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl} }
func press(m *model, k tea.KeyPressMsg) tea.Cmd {
	_, cmd := m.Update(k)
	return cmd
}

func TestManagementTarget(t *testing.T) {
	m := newModel(false)
	ps := fixture()
	m.Update(snapshot{panes: ps})
	for i, key := range []string{"new-session", "new-window", "split"} {
		m.move(i)
		press(m, ctrl('n'))
		if m.overlay.key != key {
			t.Fatal(i, m.overlay.key)
		}
		press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
	}
	press(m, ctrl('d'))
	if m.overlay != nil {
		t.Fatal("detach offered for pane")
	}
	m.move(1)
	press(m, ctrl('x'))
	press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.overlay == nil || m.busy {
		t.Fatal("Enter confirmed kill")
	}
	m.Update(tea.PasteMsg{Content: "y"})
	if m.overlay == nil || m.busy {
		t.Fatal("paste confirmed kill")
	}
	ps[0].wname = "external rename"
	m.Update(snapshot{panes: ps})
	if m.overlay != nil || !strings.Contains(m.notice, "cancelled") {
		t.Fatal("stale window")
	}
	m.move(0)
	press(m, ctrl('d'))
	ps[0].clients++
	m.Update(snapshot{panes: ps})
	if m.overlay != nil {
		t.Fatal("client count changed")
	}
	press(m, ctrl('x'))
	m.Update(snapshot{panes: ps[2:]})
	if m.overlay != nil || m.busy {
		t.Fatal("confirmation followed selection")
	}
}

func TestPaletteLayout(t *testing.T) {
	m := newModel(false)
	m.Update(snapshot{panes: fixture()})
	for _, size := range []tea.WindowSizeMsg{{Width: 32, Height: 8}, {Width: 65, Height: 16}, {Width: 160, Height: 32}} {
		m.Update(size)
		for _, key := range []tea.KeyPressMsg{ctrl('k'), ctrl('d'), ctrl('x'), ctrl('r')} {
			press(m, key)
			lines := strings.Split(m.View().Content, "\n")
			if len(lines) != size.Height {
				t.Fatal(size, len(lines))
			}
			for _, s := range lines {
				if lipgloss.Width(s) != size.Width {
					t.Fatal(size, s)
				}
			}
			press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
			if m.overlay != nil || m.jump != "" {
				t.Fatal("escape did not cancel")
			}
		}
	}
}

func TestSmartRename(t *testing.T) {
	for _, tab := range []int{overview, pending, active, recent, snoozed, workspace} {
		m := newModel(false)
		m.tab = tab
		p := fixture()[1]
		p.panes = 1
		p.mark = marker{id: "req", updated: 1}
		p.state = "input"
		if tab == snoozed {
			p.mark.until = 10000
		}
		if tab == recent {
			p.state = ""
			p.mark = marker{}
			p.clear = receipt{m.now.Unix(), "done", "done"}
			p.running = false
		}
		m.Update(snapshot{panes: []pane{p}})
		if tab == workspace {
			m.move(1)
		}
		if m.selected().id != p.id || m.selected().kind == session {
			t.Fatalf("tab %d missing test row", tab)
		}
		press(m, ctrl('r'))
		if m.overlay == nil || m.overlay.title() != "Rename window" {
			t.Fatalf("tab %d expected window", tab)
		}
		press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
		press(m, ctrl('k'))
		m.Update(tea.PasteMsg{Content: "rename pane"})
		press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
		if m.overlay == nil || m.overlay.title() != "Rename pane" || !m.overlay.editing() {
			t.Fatalf("tab %d missing pane override", tab)
		}
		press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
		press(m, ctrl('r'))
		p.panes = 2
		other := fixture()[0]
		other.panes = 2
		m.Update(snapshot{panes: []pane{other, p}})
		if m.overlay != nil || !strings.Contains(m.notice, "cancelled") {
			t.Fatalf("tab %d kept stale rename", tab)
		}
	}
}

func TestFilteredSplitRename(t *testing.T) {
	m := newModel(false)
	ps := fixture()[:2]
	ps[0].panes, ps[1].panes = 2, 2
	m.Update(snapshot{panes: ps})
	m.Update(tea.PasteMsg{Content: "Builder"})
	press(m, ctrl('r'))
	if m.overlay == nil || m.overlay.title() != "Rename pane" || m.overlay.target.id != ps[1].id {
		t.Fatal("filtered split should rename pane")
	}
}
