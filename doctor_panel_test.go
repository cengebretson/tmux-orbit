package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func sampleDoctor() *doctorPanel {
	return &doctorPanel{version: "1.2.3", at: time.Unix(10000, 0).UTC(), checks: []doctorCheck{
		{"OK", "Command", "orbit available on PATH"},
		{"OK", "Git", "available"},
		{"OK", "tmux", "1 attached client"},
		{"OK", "PR provider", "GitHub · workspace · refresh 2m"},
		{"FAIL", "GitHub", "missing credentials · run gh auth login"},
		{"INFO", "Worker", "disabled · optional"},
		{"WARN", "Symbols", "visor · font missing · check user fonts or run scripts/install-font.sh"},
	}}
}

func TestDoctorPalette(t *testing.T) {
	for _, m := range []*model{dashboard(), pullFixture(), overviewFixture()} {
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
		press(m, ctrl('k'))
		m.Update(tea.PasteMsg{Content: "doctor"})
		if m.overlay == nil || len(m.overlay.options) != 1 || m.overlay.options[0].key != "doctor" {
			t.Fatal("missing palette match")
		}
		cmd := press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
		d := m.overlay
		if cmd == nil || d == nil || d.key != "doctor" || !d.current(row{}, nil) || !strings.Contains(ansi.Strip(m.render()), "Checking your setup") {
			t.Fatal("panel did not open asynchronously")
		}
		if press(m, tea.KeyPressMsg{Code: tea.KeyF8}) != nil {
			t.Fatal("overlapping requests")
		}
		m.Update(doctorResult{d, *sampleDoctor()})
		view := ansi.Strip(m.render())
		if !strings.Contains(view, "gh auth login") || !strings.Contains(view, "Needs attention · 2") {
			t.Fatal(view)
		}
		if press(m, tea.KeyPressMsg{Code: tea.KeyF8}) == nil || m.overlay == d {
			t.Fatal("no fresh request")
		}
		m.Update(doctorResult{d, *sampleDoctor()})
		if !m.overlay.doctor.at.IsZero() {
			t.Fatal("accepted stale result")
		}
		pending := m.overlay
		press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
		m.Update(doctorResult{pending, *sampleDoctor()})
		if m.overlay != nil {
			t.Fatal("late result reopened Doctor")
		}
	}
}

func TestDoctorScroll(t *testing.T) {
	m := dashboard()
	m.Update(tea.WindowSizeMsg{Width: 42, Height: 14})
	m.openDoctor()
	d := m.overlay
	d.doctor = sampleDoctor()
	press(m, tea.KeyPressMsg{Code: tea.KeyEnd})
	if d.index == 0 {
		t.Fatal("narrow report did not scroll")
	}
	for _, size := range [][2]int{{42, 14}, {32, 8}, {84, 24}, {150, 45}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view := strings.Split(ansi.Strip(m.render()), "\n")
		if len(view) != size[1] {
			t.Fatal("wrong height")
		}
		for _, line := range view {
			if ansi.StringWidth(line) != size[0] {
				t.Fatal("wrong width", line)
			}
		}
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyHome})
	if d.index != 0 {
		t.Fatal("home")
	}
}
