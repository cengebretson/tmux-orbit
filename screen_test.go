package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Store visible cells as reviewable text. Check the untrimmed widths separately.
func TestOrbitScreens(t *testing.T) {
	for _, tc := range []struct {
		name  string
		w, h  int
		plain bool
	}{
		{"pulls-narrow", 42, 14, true}, {"cleanup-selected", 106, 26, false}, {"overview", 86, 24, true}, {"actions", 116, 30, false}, {"doctor", 102, 26, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := pullFixture()
			if tc.name == "overview" {
				m = overviewFixture()
			}
			m.static, m.plain, m.softCaps, m.orbitSymbols = true, tc.plain, !tc.plain, !tc.plain
			m.now = time.Unix(10000, 0).UTC()
			m.preview = false
			m.Update(tea.WindowSizeMsg{Width: tc.w, Height: tc.h})
			switch tc.name {
			case "pulls-narrow":
				m.selected().pr.Title = "Fix retry behavior for long task names"
			case "cleanup-selected":
				m.trees.active, m.trees.unified = true, true
				m.trees.branches = []worktree{readyBranch(2), readyBranch(3), readyBranch(4)}
				m.trees.branches[2].protected = true
				m.rebuild()
				m.selectReady(false)
			case "doctor":
				m.openDoctor()
				m.overlay.doctor = sampleDoctor()
			case "actions":
				m.openAction("ctrl+k")
			}
			lines := strings.Split(ansi.Strip(m.render()), "\n")
			if len(lines) != tc.h {
				t.Fatalf("height %d", len(lines))
			}
			for i, line := range lines {
				if n := ansi.StringWidth(line); n != tc.w {
					t.Fatalf("row %d width %d", i, n)
				}
				lines[i] = strings.TrimRight(line, " ")
			}
			got := strings.Join(lines, "\n") + "\n"
			path := filepath.Join("testdata", "screens", tc.name+".golden")
			if os.Getenv("ORBIT_UPDATE_SCREENS") == "1" {
				if err := os.WriteFile(path, []byte(got), 0644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(want) != got {
				t.Errorf("screen differs from %s\n%s", path, got)
			}
		})
	}
}
