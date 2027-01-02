package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func workerHome(t *testing.T) string {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	return home
}

func TestWorkerStatus(t *testing.T) {
	workerHome(t)
	if (pullConfig{provider: "custom"}).workerStatus() != workerUnknown || (pullConfig{provider: "github"}).workerStatus() != workerOff {
		t.Fatal("disabled worker")
	}
	c := pullConfig{provider: "github", backgroundServer: "13"}
	if c.workerStatus() != workerStopped {
		t.Fatal("missing lock")
	}
	path := strings.TrimSuffix(branchSocket("13"), ".sock") + ".lock"
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if c.workerStatus() != workerStopped {
		t.Fatal("stale lock")
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	if c.workerStatus() != workerRunning {
		t.Fatal("live lock")
	}
}

func TestWorkerBadge(t *testing.T) {
	for status, label := range map[workerStatus]string{workerOff: "○ Worker off", workerRunning: "● Worker on", workerStopped: "▲ Worker stopped"} {
		m := pullFixture()
		m.static = true
		m.worker = status
		for _, w := range []int{20, 32, 39, 45, 60, 100} {
			nav, hits := m.pullNavigation(w)
			if l.Width(nav) != w && w >= 32 {
				t.Fatalf("width %d: %q", w, ansi.Strip(nav))
			}
			if w == 100 && !strings.Contains(ansi.Strip(nav), label) {
				t.Fatalf("missing %q in %q", label, ansi.Strip(nav))
			}
			for i := 1; i < len(hits); i++ {
				if hits[i].start < hits[i-1].end {
					t.Fatal("overlapping targets")
				}
			}
		}
		_, hits := m.pullNavigation(m.pullNavWidth())
		last := hits[len(hits)-1]
		if last.tab != workerHit {
			t.Fatal("missing target")
		}
		m.Update(tea.MouseClickMsg{X: last.start + 3, Y: m.pullNavY(), Button: tea.MouseLeft})
		if m.overlay == nil || m.overlay.key != "doctor" {
			t.Fatal("click did not open doctor")
		}
	}
	for variant := range 4 {
		seen := map[string]bool{}
		for _, status := range []workerStatus{workerOff, workerRunning, workerStopped} {
			m := pullFixture()
			m.worker, m.orby, m.orbitSymbols = status, variant, true
			icon := ansi.Strip(m.workerBadge(3))
			if icon == "" || strings.ContainsAny(icon, "○●▲") || seen[icon] {
				t.Fatalf("Orby %d status %d: %q", variant, status, icon)
			}
			seen[icon] = true
			m.plain = true
			if !strings.ContainsAny(m.workerBadge(3), "○●▲") {
				t.Fatal("plain mode used a font glyph")
			}
		}
	}
	m := pullFixture()
	m.worker = workerUnknown
	if nav, _ := m.pullNavigation(100); strings.Contains(nav, "Worker") {
		t.Fatal("status shown without a GitHub provider")
	}
}

// A single failed tmux call used to end the worker for good.
func TestWorkerSurvivesTmuxFailure(t *testing.T) {
	workerPoll = time.Millisecond
	t.Cleanup(func() { workerPoll = 15 * time.Second })
	for name, tc := range map[string]struct {
		server string
		calls  int
	}{
		"live server": {strconv.Itoa(os.Getpid()), 5},
		"gone server": {"999999999", 2},
	} {
		t.Run(name, func(t *testing.T) {
			dir := workerHome(t)
			t.Setenv("PATH", dir+":/usr/bin:/bin")
			t.Setenv("WORKER_CALLS", filepath.Join(dir, "calls"))
			// Call 1 reads the server ID, calls 2 and 3 fail, then the worker recovers
			// and stops normally because the option is off.
			script := `#!/bin/sh
echo x >> "$WORKER_CALLS"
n=$(wc -l < "$WORKER_CALLS")
case "$n" in
 *1) echo ` + tc.server + ` ;;
 *2|*3) exit 1 ;;
 *4) echo 's:w.p' ;;
 *) printf 'on\t\t\t\t\t\toff\t` + tc.server + `\n' ;;
esac
`
			if err := os.WriteFile(filepath.Join(dir, "tmux"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			if err := runBackground(); err != nil {
				t.Fatal(err)
			}
			data, _ := os.ReadFile(os.Getenv("WORKER_CALLS"))
			if got := strings.Count(string(data), "x"); got != tc.calls {
				t.Fatalf("made %d tmux calls, want %d", got, tc.calls)
			}
		})
	}
}
