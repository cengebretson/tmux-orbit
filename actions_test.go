package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func press(m *model, k tea.KeyType) tea.Cmd {
	_, cmd := m.Update(tea.KeyMsg{Type: k})
	return cmd
}

func TestManagementTarget(t *testing.T) {
	m := newModel(false)
	ps := fixture()
	m.Update(snapshot{panes: ps})
	for i, key := range []string{"new-session", "new-window", "split"} {
		m.move(i)
		press(m, tea.KeyCtrlN)
		if m.overlay.key != key {
			t.Fatal(i, m.overlay.key)
		}
		press(m, tea.KeyEsc)
	}
	press(m, tea.KeyCtrlD)
	if m.overlay != nil {
		t.Fatal("detach offered for pane")
	}
	m.move(1)
	press(m, tea.KeyCtrlX)
	press(m, tea.KeyEnter)
	if m.overlay == nil || m.busy {
		t.Fatal("Enter confirmed kill")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y"), Paste: true})
	if m.overlay == nil || m.busy {
		t.Fatal("paste confirmed kill")
	}
	ps[0].wname = "external rename"
	m.Update(snapshot{panes: ps})
	if m.overlay != nil || !strings.Contains(m.notice, "cancelled") {
		t.Fatal("stale window")
	}
	m.move(0)
	press(m, tea.KeyCtrlD)
	ps[0].clients++
	m.Update(snapshot{panes: ps})
	if m.overlay != nil {
		t.Fatal("client count changed")
	}
	press(m, tea.KeyCtrlX)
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
		for _, key := range []tea.KeyType{tea.KeyCtrlK, tea.KeyCtrlD, tea.KeyCtrlX, tea.KeyCtrlR} {
			press(m, key)
			lines := strings.Split(m.View(), "\n")
			if len(lines) != size.Height {
				t.Fatal(size, len(lines))
			}
			for _, s := range lines {
				if lipgloss.Width(s) != size.Width {
					t.Fatal(size, s)
				}
			}
			press(m, tea.KeyEsc)
			if m.overlay != nil || m.jump != "" {
				t.Fatal("escape did not cancel")
			}
		}
	}
}
