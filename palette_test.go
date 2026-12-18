package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestContextualChoices(t *testing.T) {
	m := dashboard()
	check := func(want, absent []string) {
		t.Helper()
		labels := map[string]bool{}
		for _, c := range m.choices() {
			labels[c.title] = true
		}
		for _, label := range want {
			if !labels[label] {
				t.Errorf("missing %q in %v", label, labels)
			}
		}
		for _, label := range absent {
			if labels[label] {
				t.Errorf("unexpected %q in %v", label, labels)
			}
		}
	}
	check([]string{"Acknowledge", "View terminal", "Copy branch", "Hide preview"}, []string{"Snooze", "Resume", "Detach all clients"})
	m.list[0].mark.id = ""
	check(nil, []string{"Acknowledge", "Snooze"})
	m.changeView(workspace)
	m.Update(snapshot{panes: fixture()})
	m.move(0)
	check([]string{"Rename session", "Kill session"}, []string{"Detach all clients", "View terminal", "Copy directory", "Split pane", "Pin in Agents"})
	m.list[0].clients = 2
	check([]string{"Detach all clients"}, nil)
	m.move(1)
	check([]string{"Rename window"}, []string{"Detach all clients", "Split pane", "View terminal", "Kill pane"})
	m.move(3)
	m.preview = false
	m.repo.branch = "Detached HEAD"
	check([]string{"Show preview", "Split pane", "Pin in Agents", "Rename pane"}, []string{"Copy branch", "Hide preview", "Detach all clients"})
	m.preview, m.terminal = true, true
	check([]string{"View details"}, []string{"View terminal"})
}

func TestPaletteSectionsAndClicks(t *testing.T) {
	m := dashboard()
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 42})
	press(m, ctrl('k'))
	d := m.overlay
	box := d.bounds(m.innerWidth(), m.bodyHeight())
	if !d.headings(box) {
		t.Fatal("expected headings")
	}
	var groups []string
	next := 0
	for i := box.start; i < box.height-1; i++ {
		j, heading := d.paletteIndex(i, box)
		if j != next {
			t.Fatal("out of sequence", i, j, next)
		}
		before := d.index
		m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 3 + box.x + 5, Y: m.bodyY() + box.y + i})
		if heading {
			if d.index != before || d.hover != 0 {
				t.Fatal("heading selected")
			}
			groups = append(groups, d.options[j].group().name)
		} else {
			if d.index != next || m.overlay != d {
				t.Fatal("wrong click", i, d.index)
			}
			next++
		}
	}
	if next != len(d.options) || strings.Join(groups, ",") != "Navigation,Requests,Workspace,Utilities,Danger zone" {
		t.Fatal(groups, next)
	}
	m.Update(tea.PasteMsg{Content: "kill"})
	if d.headings(box) || len(d.options) != 1 || d.options[0].key != "ctrl+x" {
		t.Fatal("expected flat filtered matches")
	}
	if !strings.Contains(ansi.Strip(d.paletteLine(box.start, box, m)), "Kill pane") {
		t.Fatal("top match misplaced")
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.busy || m.overlay == nil || m.overlay.key != "ctrl+x" {
		t.Fatal("confirmation bypassed")
	}
}

func TestPaletteCompactSelection(t *testing.T) {
	m := dashboard()
	press(m, ctrl('k'))
	d := m.overlay
	for _, width := range []int{32, 48, 72, 130} {
		for _, height := range []int{3, 5, 10, 18, 36} {
			for i, item := range d.options {
				d.index = i
				b := d.bounds(width, height)
				found := false
				for y := b.start; y < b.height-1; y++ {
					j, heading := d.paletteIndex(y, b)
					line := d.paletteLine(y, b, m)
					if l.Width(line) != b.width-2 {
						t.Fatal(width, height, l.Width(line))
					}
					if !heading && j == i {
						found = true
					}
				}
				if !found {
					t.Fatal("selection hidden", width, height, item)
				}
			}
		}
	}
}

func TestDialogBackdropCaps(t *testing.T) {
	for _, soft := range []bool{false, true} {
		m := smartFixture()
		m.plain, m.softCaps = false, soft
		m.Update(tea.WindowSizeMsg{Width: 180, Height: 42})
		left, right := m.caps(surface, mantle)
		left, right = ansi.Strip(left), ansi.Strip(right)
		body := func() []string {
			lines := strings.Split(ansi.Strip(m.render()), "\n")
			return lines[m.bodyY() : m.bodyY()+m.bodyHeight()]
		}
		before := body()
		if !strings.Contains(strings.Join(before, ""), left) {
			t.Fatal("fixture has no pills")
		}
		press(m, ctrl('k'))
		box := m.overlay.bounds(m.innerWidth(), m.bodyHeight())
		var foreground bool
		for i, s := range body() {
			if l.Width(s) != l.Width(before[i]) {
				t.Fatal("backdrop shifted", i)
			}
			if i >= box.y && i < box.y+box.height {
				start := box.x + 3
				foreground = foreground || strings.Contains(ansi.Cut(s, start, start+box.width), left)
				s = ansi.Cut(s, 0, start) + ansi.Cut(s, start+box.width, m.w)
			}
			if strings.ContainsAny(s, left+right) {
				t.Fatalf("stray caps %q", s)
			}
		}
		if !foreground {
			t.Fatal("palette lost its caps")
		}
		press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
		if !strings.Contains(strings.Join(body(), ""), left) {
			t.Fatal("caps not restored")
		}
	}
}
