package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type dashboardResult struct {
	client            *orbitClient
	previous, message string
}

// Re-resolve the origin on every jump. The attached client can move
// independently while the dashboard is open, and tty names are reusable.
func dashboardJump(bound orbitClient, target string, back bool) tea.Cmd {
	return func() tea.Msg {
		c, err := clientFor(bound.name)
		if err != nil || c.attachment != bound.attachment {
			return dashboardResult{message: "Client changed · reopen Orbit with --client"}
		}
		if back {
			target = c.read("back")
		}
		snap := load()
		valid := false
		for _, p := range snap.panes {
			if target == p.target() || target == p.session+":" || target == p.session+":"+p.window {
				valid = true
				break
			}
		}
		if snap.err != nil || !valid {
			return dashboardResult{message: "Target unavailable · refresh and try again"}
		}
		if err := c.jump(target); err != nil {
			return dashboardResult{message: "Jump failed · check the attached client"}
		}
		current, err := clientFor(c.name)
		if err != nil || current.attachment != bound.attachment {
			return dashboardResult{message: "Client changed · reopen Orbit"}
		}
		done := dashboardResult{client: &current, previous: current.read("back"), message: "Switched " + c.name}
		if err := focusGhostty(current.tty); err != nil {
			done.message = "tmux switched · Ghostty focus unavailable"
		}
		return done
	}
}

const ghosttyFocus = `on run argv
set targetTTY to item 1 of argv
if application "Ghostty" is not running then return "missing"
tell application "Ghostty"
 repeat with surfaceRef in every terminal
  if tty of surfaceRef is targetTTY then
   focus (contents of surfaceRef)
   return "focused"
  end if
 end repeat
end tell
return "missing"
end run`

func focusGhostty(tty string) error {
	if runtime.GOOS != "darwin" || os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != "" || os.Getenv("TERM_PROGRAM") != "ghostty" {
		return nil
	}
	if !strings.HasPrefix(tty, "/dev/") {
		return errors.New("invalid tty")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", ghosttyFocus, tty).Output()
	if err != nil || strings.TrimSpace(string(out)) != "focused" {
		return errors.New("Ghostty terminal not found")
	}
	return nil
}
