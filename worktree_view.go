package main

import (
	"context"
	"fmt"
	"os/exec"

	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

func (m *model) treeChoices() []choice {
	r := m.selected()
	var opts []choice
	if m.trees.run == nil {
		opts = []choice{{"tree-refresh", "Refresh " + m.treeName()}}
	}
	if m.trees.unified {
		if m.trees.run == nil && !m.trees.loading {
			opts = append(opts, choice{"tree-audit", "Preview audit prompt for Codex / Claude"})
		}
	} else {
		opts = append(opts, choice{"tree-unified", "Open Cleanup"})
	}
	if m.trees.marks != nil {
		if len(m.trees.marks) > 0 && !(m.trees.unified && m.trees.audit) {
			opts = append([]choice{{"tree-bulk", fmt.Sprintf("Clean up selected (%d)", len(m.trees.marks))}}, opts...)
		}
		return append(opts, choice{"tree-mode", "Cancel cleanup mode"})
	}
	if m.trees.run == nil && !m.trees.loading {
		opts = append(opts, choice{"tree-mode", "Select for cleanup"})
	}
	if r.tree == nil {
		return opts
	}
	if r.id != "" {
		label := "Jump to " + r.location()
		if r.agentRank() > 0 {
			label = "Jump to agent · " + r.location()
		}
		opts = append(opts, choice{"enter", label})
	}
	if r.pr != nil {
		opts = append(opts, choice{"pr-open", "Open pull request"})
		if r.pr.Jira.URL != "" {
			opts = append(opts, choice{"pr-issue", "Open Jira issue"})
		}
	}
	if !r.tree.branchOnly {
		opts = append(opts, choice{"tree-path", "Copy worktree path"})
	}
	if r.section == readyGroup && m.trees.run == nil && !m.trees.loading {
		if r.tree.branchOnly {
			if r.tree.archiveOnly() {
				return append(opts, choice{"tree-branch", "Archive local branch · keep commits"})
			}
			return append(opts, choice{"tree-branch", "Delete local branch"})
		}
		opts = append(opts, choice{"tree-remove", "Remove worktree · keep branch"})
		if !r.tree.checkoutOnly() {
			opts = append(opts, choice{"tree-delete", "Remove worktree and local branch"})
		}
	}
	return opts
}

func (m *model) treeAction(key string) tea.Cmd {
	if key == "tree-unified" {
		return m.toggleCleanup()
	}
	if key == "tree-audit" {
		return m.auditPreview()
	}
	if key == "tree-mode" {
		if m.trees.marks != nil {
			m.trees.marks = nil
		} else if m.trees.run == nil && !m.trees.loading {
			m.trees.marks = map[string]worktree{}
		}
		return nil
	}
	if key == "tree-bulk" {
		return m.previewBulk()
	}
	if key == "tree-refresh" {
		m.trees.marks = nil
		return m.requestTrees(true)
	}
	r := m.selected()
	if r.tree == nil {
		return nil
	}
	target := *r.tree
	switch key {
	case "tree-path":
		return func() tea.Msg {
			if copyBuffer(target.path) != nil {
				return copyResult("Copy failed")
			}
			return copyResult("Copied worktree path")
		}
	case "tree-remove", "tree-delete", "tree-branch":
		if r.section == readyGroup && m.trees.run == nil && !m.trees.loading && !(key == "tree-delete" && target.checkoutOnly()) {
			m.openAction(key)
		}
	case "enter":
		if r.id != "" {
			return func() tea.Msg {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				out, err := exec.CommandContext(ctx, "tmux", "display-message", "-p", "-t", r.id, "#{pane_current_path}").Output()
				return pullJump{r.key, r.destination(), err == nil && inTree(strings.TrimSuffix(string(out), "\n"), first(target.path, target.checkedPath))}
			}
		}
		if r.pr != nil {
			return m.pullAction("pr-open")
		}
		m.expand(false)
	}
	return nil
}

func treeRemoval(key string) bool {
	return key == "tree-bulk" || key == "tree-branch" || key == "tree-remove" || key == "tree-delete"
}
