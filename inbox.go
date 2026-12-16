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
	snoozed
	recent
	overview
	tabCount
)

var tabs = [tabCount]string{"Workspace", "Inbox", "Agents", "Snoozed", "History", "Overview"}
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
	case "command_failed":
		return "Command failed"
	case "response_ready":
		return "Response ready"
	case "task_complete":
		return "Task completed"
	case "permission_request":
		return "Permission requested"
	case "input_required":
		return "Input required"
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
		case "resumed":
			label = "Reminder resumed"
		default:
			if strings.HasPrefix(action, "snoozed ") {
				label = "Snoozed for " + strings.TrimPrefix(action, "snoozed ")
			}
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
		include := tab == recent && p.clear.at > 0 || tab == pending && known && p.mark.until == 0 || tab == snoozed && known && p.mark.until > 0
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
		case snoozed:
			return a.mark.until < b.mark.until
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

func (m *model) switchView(key string) {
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
		if tab == pending || tab == snoozed {
			tab = overview
		}
		for i, t := range navigationTabs {
			if t == tab {
				tab = navigationTabs[(i+step+len(navigationTabs))%len(navigationTabs)]
				break
			}
		}
	}
	m.changeView(tab)
}

type action struct {
	paneID, markerID, verb string
	until                  int64
}

func (a action) current(r row) bool {
	return r.id == a.paneID && r.mark.id == a.markerID && r.mark.until == a.until
}

type result string

func (a action) run(minutes string) tea.Cmd {
	return func() tea.Msg {
		if a.verb == "ack" || a.verb == "snooze" {
			raw, err := tm("display-message", "-p", "-t", a.paneID, "#{pane_id}|#{@agent_pane_attention_id}|#{@agent_pane_snooze_until}")
			if err != nil || raw != fmt.Sprintf("%s|%s|%s", a.paneID, a.markerID, deadline(a.until)) {
				if a.verb == "snooze" {
					return result("Request changed · snooze cancelled")
				}
				return result("Request changed · acknowledgement cancelled")
			}
		}
		args := []string{a.verb, "--target", a.paneID, "--marker-id", a.markerID}
		if a.verb == "ack" {
			args = append(args, "--expect-until", fmt.Sprint(a.until))
		}
		if a.verb == "snooze" {
			args = append(args, "--minutes", minutes)
		}
		if a.verb == "wake" {
			args = append(args, "--until", fmt.Sprint(a.until))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, attentionCLI(), args...)
		cmd.Env = append(os.Environ(), "TMUX_ATTENTION_OWNER=")
		output, err := cmd.Output()
		if err != nil {
			return result("Action failed · check tmux-attention")
		}
		if strings.TrimSpace(string(output)) == "stale" {
			if a.verb == "ack" {
				return result("Request changed · acknowledgement cancelled")
			}
			return result("Request changed · snooze cancelled")
		}
		// A failed tmux guard can still return success. Read back the original pane.
		raw, err := tm("display-message", "-p", "-t", a.paneID, "#{pane_id}|#{@agent_pane_attention_id}|#{@agent_pane_snooze_until}")
		f := strings.Split(raw, "|")
		if err != nil || len(f) != 3 || f[0] != a.paneID {
			return result("Pane unavailable")
		}
		if a.verb == "ack" && f[1] == "" {
			return result("Acknowledged")
		}
		if f[1] != a.markerID {
			return result("Request changed · list refreshed")
		}
		if a.verb == "wake" && f[2] == "" {
			return result("Resumed")
		}
		if a.verb == "snooze" && num(f[2]) > 0 {
			return result("Snoozed for " + minutes + " minutes")
		}
		return result("Request changed · check current status")
	}
}
func (m *model) act(key string) tea.Cmd {
	if m.err != nil || m.busy {
		return nil
	}
	r := m.selected()
	if m.prompt != nil {
		a := *m.prompt
		m.prompt = nil
		minutes := map[string]string{"1": "5", "2": "15", "3": "30", "4": "60"}[key]
		if minutes == "" {
			return nil
		}
		if !a.current(r) {
			m.notice = "Request changed · snooze cancelled"
			return nil
		}
		m.epoch++
		m.busy = true
		return a.run(minutes)
	}
	if !m.canManageMarker() {
		return nil
	}
	if _, err := exec.LookPath(attentionCLI()); err != nil || r.mark.id == "" {
		m.notice = "Actions require tmux-attention and a marker ID"
		return nil
	}
	a := action{r.id, r.mark.id, "ack", r.mark.until}
	switch key {
	case "ctrl+g":
		return m.stageAck(a)
	case "snooze":
		if r.mark.until != 0 {
			return nil
		}
		a.verb = "snooze"
		m.prompt = &a
		return nil
	case "ctrl+o":
		if r.mark.until == 0 {
			return nil
		}
		a.verb = "wake"
	}
	m.epoch++
	m.busy = true
	return a.run("")
}
