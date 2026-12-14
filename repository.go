package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Only inspect the selected pane's directory. No remote or GitHub calls.
type repository struct {
	gen          int
	root, branch string
}

func inspect(gen int, path string) tea.Cmd {
	return func() tea.Msg {
		info := repository{gen: gen}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "git", "-C", path, "rev-parse", "--show-toplevel", "--abbrev-ref", "HEAD").Output()
		if err != nil {
			return info
		}
		lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
		if len(lines) == 2 {
			info.root = safe(filepath.Base(lines[0]))
			info.branch = safe(lines[1])
			if info.branch == "HEAD" {
				info.branch = "Detached HEAD"
			}
		}
		return info
	}
}
