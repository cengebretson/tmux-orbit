package main

import (
	"os"
	"strings"
	"testing"
	"time"

	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestOrbitSymbols(t *testing.T) {
	m := dashboard()
	m.orbitSymbols, m.plain, m.static = true, false, false
	for i := 0; i < 48; i++ {
		if l.Width(string(rune(symbolBase+i))) != 1 {
			t.Fatalf("glyph %d does not fit a cell", i)
		}
	}
	for key, g := range actionIcons {
		if m.symbol(g) == g {
			t.Errorf("missing action %s", key)
		}
	}
	for _, tab := range []int{overview, workspace, active, recent, pending, snoozed} {
		m.changeView(tab)
		screen := ansi.Strip(m.View().Content)
		if !strings.Contains(screen, m.symbol("◉")) {
			t.Fatalf("missing Orbit mark on %d", tab)
		}
		for _, line := range strings.Split(screen, "\n") {
			if l.Width(line) > m.w {
				t.Fatal("overflow", tab)
			}
		}
	}
	m.plain = true
	if m.workingGlyph() != "●" || m.icon("󰚩") != "" || m.symbol("★") != "★" {
		t.Fatal("plain fallback")
	}
}

func TestOrbitSymbolPreset(t *testing.T) {
	preset, err := os.ReadFile("font/attention.conf")
	if err != nil {
		t.Fatal(err)
	}
	m := dashboard()
	m.orbitSymbols, m.plain, m.static = true, false, false
	var frames []string
	for i := range faceLoop {
		m.now = time.UnixMilli(int64(i) * 200)
		frames = append(frames, m.workingGlyph())
	}
	if !strings.Contains(string(preset), strings.Join(frames, ",")) {
		t.Fatal("tmux and picker animation differ")
	}
	m.static = true
	if m.workingGlyph() != string(rune(symbolBase)) {
		t.Fatal("static face")
	}
}

func TestOrbyPresets(t *testing.T) {
	for i := 0; i < 105; i++ {
		if l.Width(string(rune(orbyBase+i))) != 1 {
			t.Fatalf("glyph %d is not one cell", i)
		}
	}
	for i, name := range orbyNames {
		m := dashboard()
		m.orbitSymbols, m.orby, m.static, m.plain = true, i+1, false, false
		var frames []string
		for j := range orbyLoop {
			m.now = time.UnixMilli(int64(j) * 200)
			frames = append(frames, m.workingGlyph())
		}
		data, err := os.ReadFile("font/v2/" + name + ".conf")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), strings.Join(frames, ",")) {
			t.Fatal("preset mismatch", name)
		}
		m.static = true
		if m.workingGlyph() != orbyGlyph(m.orby, 0) || m.workingGlyph() == m.symbol("󰚩") {
			t.Fatal("identity collision", name)
		}
		for _, tab := range navigationTabs {
			m.changeView(tab)
			screen := ansi.Strip(m.View().Content)
			if !strings.Contains(screen, m.symbol("◉")) {
				t.Fatal("missing logo", name, tab)
			}
			for _, line := range strings.Split(screen, "\n") {
				if l.Width(line) > m.w {
					t.Fatal("overflow", name, tab)
				}
			}
		}
	}
}
func TestSymbolPreview(t *testing.T) {
	for v := 0; v <= 3; v++ {
		p := symbolPreview{width: 72, height: 22, variant: v}
		lines := strings.Split(ansi.Strip(p.View().Content), "\n")
		if len(lines) != 22 || !strings.Contains(lines[0], "ORBIT SYMBOLS") {
			t.Fatal("preview sizing", len(lines))
		}
		for _, line := range lines {
			if l.Width(line) != 72 {
				t.Fatalf("preview width %d %q", l.Width(line), line)
			}
		}
	}
}

func TestSymbolPreviewTabComparison(t *testing.T) {
	for variant := 1; variant <= 3; variant++ {
		for frame := range orbyLoop {
			p := symbolPreview{width: 72, height: 26, variant: variant, frame: frame}
			lines := strings.Split(ansi.Strip(p.View().Content), "\n")
			face := []rune(orbyGlyph(variant, int(orbyLoop[frame]-'a')))[0]
			for i, glyph := range []rune{face + 105, face} {
				if len(lines) != 26 || l.Width(lines[i+2]) != 72 || !strings.Contains(lines[i+2], string(glyph)+" scripts") {
					t.Fatalf("misaligned preview for variant %d frame %d", variant, frame)
				}
			}
		}
	}
}

func TestAttentionPinOverride(t *testing.T) {
	m := dashboard()
	m.orbitSymbols, m.orby, m.plain = true, 1, false
	const prefix = "?\t!\tR\tD\tI\tS\tW\toff\t\t"
	m.icons = parseIcons(prefix + "P")
	if m.symbol("★") != "P" || m.icon(actionIcons["favorite"]) != "P  " {
		t.Fatal("missing pin override on card or palette")
	}
	m.plain = true
	if m.symbol("★") != "★" || m.icon(actionIcons["favorite"]) != "" {
		t.Fatal("plain mode must ignore the override")
	}
	m.plain = false
	for _, invalid := range []string{"", " ", "ab", "文"} {
		m.icons = parseIcons(prefix + invalid)
		if m.symbol("★") != string(rune(orbyBase+28)) {
			t.Fatalf("expected preset fallback for %q", invalid)
		}
	}
}

func TestHeaderPreview(t *testing.T) {
	p := symbolPreview{width: 72, height: 30}
	view := ansi.Strip(p.View().Content)
	for cp := rune(0xF51E4); cp <= 0xF51EE; cp++ {
		if !strings.ContainsRune(view, cp) {
			t.Fatalf("missing %U", cp)
		}
	}
	if l.Width(view) != 72 {
		t.Fatal("header exceeds preview width")
	}
}

func TestSessionPuzzle(t *testing.T) {
	m := overviewFixture()
	m.orbitSymbols, m.plain = true, false
	const puzzle = "\U000F51E4"
	for _, variant := range []int{0, 1} {
		m.orby = variant
		for _, tab := range []int{overview, workspace} {
			m.changeView(tab)
			if !strings.Contains(ansi.Strip(m.render()), puzzle+"  tools") {
				t.Fatalf("missing session puzzle on tab %d, variant %d", tab, variant)
			}
		}
		if m.symbol(actionIcons["new-session"]) != puzzle {
			t.Fatal("new session icon differs from session rows")
		}
	}
	m.orbitSymbols = false
	if m.symbol(sessionIcon) != "\uf12e" {
		t.Fatal("missing fallback puzzle")
	}
	m.plain = true
	if m.icon(sessionIcon) != "" {
		t.Fatal("plain sessions should have no icon")
	}
}
