package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Only inspect the selected pane's directory. No remote or GitHub calls.
type repository struct {
	gen                      int
	root, branch             string
	dir, origin, path, state string
	linked                   bool
}

func inspect(gen int, path string) tea.Cmd { return inspectProject(gen, path, false) }

func inspectProject(gen int, path string, project bool) tea.Cmd {
	return func() tea.Msg {
		info := repository{gen: gen, dir: path}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "git", "-C", path, "rev-parse", "--show-toplevel", "--abbrev-ref", "HEAD").Output()
		if err != nil {
			return info
		}
		// The root may contain newlines. Git ref names cannot.
		value := strings.TrimSuffix(string(out), "\n")
		if split := strings.LastIndexByte(value, '\n'); split >= 0 {
			info.path = value[:split]
			info.root = safe(filepath.Base(info.path))
			info.branch = safe(value[split+1:])
			if info.branch == "HEAD" {
				info.branch = "Detached HEAD"
			} else if project {
				remote, _ := treeGit(ctx, path, "config", "--get", "remote.origin.url")
				info.origin = githubRepo(remote)
				if info.origin != "" {
					f, err := os.Stat(filepath.Join(info.path, ".git"))
					info.linked = err == nil && f.Mode().IsRegular()
					info.state = checkoutState(ctx, info.path)
				}
			}
		}
		return info
	}
}
