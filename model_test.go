package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func fixture() []pane {
	a := pane{session: "$1", sname: "tools", window: "@1", wname: "editor", id: "%1", number: "0", command: "fish", agent: "Fish"}
	b := a
	b.id = "%2"
	b.number = "1"
	b.running = true
	b.agent = "Codex"
	b.label = "Builder"
	b.task = "Find tests"
	c := b
	c.session = "$2"
	c.sname = "work"
	return []pane{a, b, c}
}

func TestTree(t *testing.T) {
	m := newModel(false)
	m.Update(snapshot{panes: fixture()})
	if len(m.list) != 6 || len(agents(m.ps)) != 1 {
		t.Fatal(m.list)
	}
	m.fold(false)
	if len(m.list) != 3 || m.list[0].count != 1 {
		t.Fatal("collapse lost session or counted panes as windows")
	}
	m.Update(tea.PasteMsg{Content: "Builder"})
	if m.selected().destination() != "$1:@1.%2" {
		t.Fatal(m.selected())
	}
	m.Update(tea.KeyPressMsg{Code: 't', Mod: tea.ModCtrl})
	if m.cur().input.Value() != "" || m.selected().id != "%2" {
		t.Fatal("view state")
	}
	m.Update(tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	if m.cur().input.Value() != "Builder" {
		t.Fatal("query lost")
	}
	m.Update(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	if len(m.list) != 3 {
		t.Fatal("lost collapse state")
	}
	m.Update(tea.PasteMsg{Content: "zzzzz"})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.jump != "" {
		t.Fatal("jump with no matches")
	}
}

func TestLayouts(t *testing.T) {
	for _, width := range []int{32, 65, 80, 100, 120, 160} {
		for _, active := range []bool{false, true} {
			m := newModel(active)
			m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
			ps := fixture()
			ps[1].task = strings.Repeat("世界👋🏾", 90)
			for _, list := range [][]pane{nil, ps} {
				m.Update(snapshot{panes: list})
				for _, preview := range []bool{false, true} {
					m.preview = preview
					lines := strings.Split(m.View().Content, "\n")
					if len(lines) != 24 {
						t.Fatalf("%d lines", len(lines))
					}
					for _, line := range lines {
						if n := lipgloss.Width(line); n != width {
							t.Fatalf("width %d want %d in %s", n, width, ansi.Strip(line))
						}
					}
				}
			}
		}
	}
}

func TestSnapshot(t *testing.T) {
	f := make([]string, len(fields))
	f[0], f[1], f[2] = "$0", "@4", "%7"
	f[10], f[13], f[12], f[17] = "\033[31mhello\033[0m", "claude-123", "blocked", "123"
	ps := parse(strings.Join(f, "\t") + "\nbad")
	if len(ps) != 1 || ps[0].task != "hello" || ps[0].agent != "Claude" || ps[0].mark.until != 123 || ps[0].waiting() {
		t.Fatal(ps)
	}
}

func TestRefresh(t *testing.T) {
	m := newModel(true)
	ps := fixture()
	m.Update(snapshot{panes: ps})
	p := ps[1]
	p.id = "%7"
	p.started = 42
	m.Update(snapshot{panes: append(ps, p)})
	if m.selected().id != "%2" {
		t.Fatal("selection drifted")
	}
	m.Update(snapshot{panes: []pane{p}})
	if m.selected().id != "%7" {
		t.Fatal("vanished target")
	}
	m.Update(captured{gen: m.generation - 1, text: "stale"})
	if m.capture != "" {
		t.Fatal("late preview replaced current one")
	}
}

func TestSnapshotPathAndReceipt(t *testing.T) {
	f := make([]string, len(fields))
	f[0], f[1], f[2] = "$0", "@4", "%7"
	f[8] = "/tmp/tab%09line%0Abreak%2509"
	f[12], f[19] = "input", "abcd"
	f[len(f)-1] = "123\treview\tcheck work"
	ps := parse(strings.Join(f, "\t"))
	if len(ps) != 1 || nextRequest(ps, "") != "$0:@4.%7" {
		t.Fatal("lost waiting pane", ps)
	}
	p := ps[0]
	if p.directory() != "/tmp/tab\tline\nbreak%09" || p.path != "/tmp/tab line break%09" {
		t.Fatalf("directory %q, display %q", p.directory(), p.path)
	}
	if p.clear != (receipt{123, "review", "check work"}) || p.mark.id != "abcd" {
		t.Fatal(p.clear, p.mark)
	}
}
