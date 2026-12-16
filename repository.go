package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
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
		// The root may contain newlines. Git ref names cannot.
		value := strings.TrimSuffix(string(out), "\n")
		if split := strings.LastIndexByte(value, '\n'); split >= 0 {
			info.root = safe(filepath.Base(value[:split]))
			info.branch = safe(value[split+1:])
			if info.branch == "HEAD" {
				info.branch = "Detached HEAD"
			}
		}
		return info
	}
}
