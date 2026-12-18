package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Prefer a user-installed CLI. TPM exports its plugin root into new popups.
func attentionCLI() string {
	const name = "tmux-attention"
	if _, err := exec.LookPath(name); err != nil {
		if root := os.Getenv("TMUX_PLUGIN_MANAGER_PATH"); filepath.IsAbs(root) {
			return filepath.Join(root, name, "scripts", name)
		}
	}
	return name
}

const (
	workspace = iota
	pending
	active
	recent
	overview
	pulls
	tabCount
)

var tabs = [tabCount]string{"Workspace", "Inbox", "Agents", "History", "Overview", "PRs"}
var navigationTabs = [...]int{overview, workspace, active, recent}
var priority = map[string]int{"input": 0, "blocked": 1, "review": 2, "done": 3}

type marker struct {
	id, reason     string
	updated, until int64
}
type receipt struct {
	at            int64
	state, reason string
}
type event struct {
	change              string
	at                  int64
	label, kind, reason string
	count               int
	repeats             []int64
}

const permissionClosed = "Permission prompt closed"

func readable(s string) string {
	switch s {
	case "command_finished":
		return "Command finished"
	case "command_failed":
		return "Command failed"
	case "response_ready":
		return "Response ready"
	case "task_complete":
		return "Task completed"
	case "permission_request":
		return "Permission requested"
	case "input_required":
		return "Input"
	}
	return s
}
func timeline(entries []string) []event {
	return timelineSince(entries, 0)
}

func timelineSince(entries []string, cutoff int64) []event {
	var events []event
	for _, entry := range entries {
		f := strings.Split(entry, "  ")
		if len(f) < 3 {
			continue
		}
		stamp, err := time.ParseInLocation("2006-01-02 15:04:05", f[0], time.Local)
		if err != nil || stamp.Unix() < cutoff {
			continue
		}
		action, kind := f[1], f[2]
		reason := ""
		if len(f) > 4 {
			reason = strings.TrimPrefix(f[4], "reason=")
		}
		label := ""
		switch action {
		case "marked":
			label = map[string]string{"input": "Requested input", "review": "Ready for review", "done": "Task completed", "blocked": "Blocked"}[kind]
			if reason == "permission_request" && kind == "input" {
				label = readable(reason)
			}
			if reason == "command_failed" {
				label = "Command failed"
			}
		case "permission-finished cleared":
			label = permissionClosed
		case "ack cleared":
			label = "Acknowledged · " + kind
		case "view timer cleared":
			label = "Automatically cleared · " + kind
		case "turn-start cleared":
			label = "Started working"
		default:
			if strings.HasSuffix(action, " cleared") {
				label = "Cleared · " + kind
			}
		}
		if label == "" {
			continue
		}
		if len(events) > 0 {
			last := &events[len(events)-1]
			delta := last.at - stamp.Unix()
			if last.label == label && last.kind == kind && last.reason == reason && delta >= 0 && delta < 15*60 {
				last.count++
				last.repeats = append(last.repeats, stamp.Unix())
				continue
			}
		}
		change := ""
		if action == "marked" {
			sum := sha256.Sum256([]byte(entry))
			change = fmt.Sprintf("%x", sum[:8])
		}
		events = append(events, event{change: change, at: stamp.Unix(), label: label, kind: kind, reason: reason, count: 1})
	}
	return events
}

// Linked windows share markers. Keep the first visible path in snapshot order.
func inboxRows(ps []pane, tab int) []row {
	if tab == active {
		return agents(ps)
	}
	seen := map[string]bool{}
	var list []row
	for _, p := range ps {
		_, known := priority[p.state]
		include := tab == recent && p.clear.at > 0 || tab == pending && known && p.mark.until == 0
		if !include || seen[p.id] {
			continue
		}
		seen[p.id] = true
		list = append(list, row{pane: p, key: p.id, kind: leaf})
	}
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		switch tab {
		case recent:
			return a.clear.at > b.clear.at
		}
		if a.state != b.state {
			return priority[a.state] < priority[b.state]
		}
		return a.mark.updated > b.mark.updated
	})
	return list
}
func (p pane) waiting() bool {
	return p.mark.until == 0 && (p.state == "input" || p.state == "blocked" || p.state == "review")
}

func nextRequest(ps []pane, from string) string {
	for _, r := range inboxRows(ps, pending) {
		if r.waiting() && r.id != from {
			return r.target()
		}
	}
	return ""
}

func (m *model) navTabs() []int {
	if m.pr.provider == "" {
		return navigationTabs[:]
	}
	if m.standalone {
		return []int{workspace, pulls}
	}
	return []int{overview, workspace, active, pulls, recent}
}

func (m *model) switchView(key string) {
	nav := m.navTabs()
	tab := m.tab
	switch key {
	case "ctrl+t":
		tab = active
	case "ctrl+a":
		if tab == workspace {
			tab = m.lastInbox
			if tab == workspace {
				tab = overview
			}
		} else {
			tab = workspace
		}
	default:
		step := 1
		if key == "shift+tab" {
			step = -1
		}
		if tab == pending {
			tab = overview
		}
		for i, t := range nav {
			if t == tab {
				tab = nav[(i+step+len(nav))%len(nav)]
				break
			}
		}
	}
	m.changeView(tab)
}

type action struct {
	paneID, markerID string
	until            int64
}

func (a action) current(r row) bool {
	return r.id == a.paneID && r.mark.id == a.markerID && r.mark.until == a.until
}

type result string

func (a action) run() tea.Cmd {
	return func() tea.Msg {
		const check = "#{pane_id}|#{@agent_pane_attention_id}|#{@agent_pane_snooze_until}"
		raw, err := tm("display-message", "-p", "-t", a.paneID, check)
		if err != nil || raw != fmt.Sprintf("%s|%s|%s", a.paneID, a.markerID, deadline(a.until)) {
			return result("Request changed · acknowledgement cancelled")
		}
		args := []string{"ack", "--target", a.paneID, "--marker-id", a.markerID, "--expect-until", fmt.Sprint(a.until)}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, attentionCLI(), args...)
		cmd.Env = append(os.Environ(), "TMUX_ATTENTION_OWNER=")
		output, err := cmd.Output()
		if err != nil {
			return result("Action failed · check tmux-attention")
		}
		if strings.TrimSpace(string(output)) == "stale" {
			return result("Request changed · acknowledgement cancelled")
		}
		// A failed tmux guard can still return success. Read back the original pane.
		raw, err = tm("display-message", "-p", "-t", a.paneID, check)
		f := strings.Split(raw, "|")
		if err != nil || len(f) != 3 || f[0] != a.paneID {
			return result("Pane unavailable")
		}
		if f[1] == "" {
			return result("Acknowledged")
		}
		if f[1] != a.markerID {
			return result("Request changed · list refreshed")
		}
		return result("Request changed · check current status")
	}
}
func (m *model) acknowledge() tea.Cmd {
	if m.err != nil || m.busy || !m.canManageMarker() {
		return nil
	}
	r := m.selected()
	if _, err := exec.LookPath(attentionCLI()); err != nil || r.mark.id == "" {
		m.notice = "Actions require tmux-attention and a marker ID"
		return nil
	}
	return m.stageAck(action{r.id, r.mark.id, r.mark.until})
}
