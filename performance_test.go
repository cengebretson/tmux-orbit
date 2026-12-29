package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Measure model startup through the first frame without contacting a tmux server.
func BenchmarkStartup(b *testing.B) {
	var input strings.Builder
	for i := range 32 {
		row := make([]string, len(fields))
		copy(row, []string{"$1", fmt.Sprintf("@%d", i), fmt.Sprintf("%%%d", i), "work", "editor", fmt.Sprint(i), "0", "fish", "/tmp"})
		input.WriteString(strings.Join(row, "\t") + "\n")
	}
	raw := input.String()
	for b.Loop() {
		m := newModel(false)
		m.Update(tea.WindowSizeMsg{Width: 140, Height: 32})
		m.Update(snapshot{panes: parseAt(raw, 10000)})
		m.render()
	}
}

func BenchmarkCleanupRender(b *testing.B) {
	m := pullFixture()
	m.trees.active, m.trees.unified = true, true
	m.trees.next = time.Now().Add(time.Hour)
	for i := range 400 {
		m.trees.branches = append(m.trees.branches, readyBranch(i))
	}
	m.rebuild()
	if len(m.list) != 400 {
		b.Fatal(len(m.list))
	}
	for b.Loop() {
		m.render()
	}
}

// Exercise pagination, JSON decoding and conversion independently of network latency.
func BenchmarkPullFetch(b *testing.B) {
	page := make([]map[string]string, 50)
	details := map[string]string{}
	pages := make([][]byte, 2)
	for i := range pages {
		for j := range page {
			id := fmt.Sprint(i*50 + j + 1)
			page[j] = map[string]string{"id": id}
			node, _ := json.Marshal(map[string]any{"id": id, "state": "OPEN", "number": i*50 + j + 1, "title": "Update application", "headRefName": "feature/login", "repository": map[string]string{"nameWithOwner": "org/app"}})
			details[id] = string(node)
		}
		pages[i], _ = json.Marshal(map[string]any{"search": map[string]any{"nodes": page, "issueCount": 100, "pageInfo": map[string]any{"hasNextPage": i == 0, "endCursor": "next"}}})
	}
	do := func(_ context.Context, _ string, vars map[string]any, out any) error {
		if ids, ok := vars["ids"].([]string); ok {
			nodes := make([]string, len(ids))
			for i, id := range ids {
				nodes[i] = details[id]
			}
			raw := []byte(`{"nodes":[` + strings.Join(nodes, ",") + `]}`)
			return json.Unmarshal(raw, out)
		}
		if vars["after"] == "next" {
			return json.Unmarshal(pages[1], out)
		}
		return json.Unmarshal(pages[0], out)
	}
	for b.Loop() {
		if prs, err := queryPulls(b.Context(), do, "org/app"); err != nil || len(prs) != 100 {
			b.Fatal(len(prs), err)
		}
	}
}

func BenchmarkWorktreeScan(b *testing.B) {
	root := b.TempDir()
	b.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	b.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			b.Fatal(err, string(out))
		}
	}
	git("init", "-q", "-b", "main")
	git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-qm", "initial")
	dir := b.TempDir()
	for i := range 32 {
		git("worktree", "add", "-qb", fmt.Sprintf("feature-%d", i), fmt.Sprintf("%s/tree-%d", dir, i))
	}
	for b.Loop() {
		trees, err := linkedTrees(b.Context(), root)
		if err != nil || len(trees) != 32 {
			b.Fatal(len(trees), err)
		}
		branches, err := localBranches(b.Context(), root)
		if err != nil {
			b.Fatal(err)
		}
		attachBranches(trees, branches)
		parallel(len(trees), func(i int) { trees[i].inspect(b.Context()) })
	}
}
