package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type choice struct{ key, title string }
type dialog struct {
	target     row
	key, input string
	options    []choice
	index      int
	hover      int // one-based, zero when the pointer is outside the options
}

func (r row) level() string { return [...]string{"session", "window", "pane"}[r.kind] }
func (r row) description() string {
	if r.key == "" {
		return "Workspace"
	}
	name := r.sname
	if r.kind != session {
		name += " / " + r.wname
	}
	if r.kind == leaf {
		name += " / " + first(r.label, r.command)
	}
	return r.destination() + "  " + name
}

// A refresh may move the cursor to a neighbor. A dialog never follows it.
func (r row) sameTarget(other row) bool {
	if r.key != other.key || r.kind != other.kind || r.destination() != other.destination() || r.description() != other.description() {
		return false
	}
	if r.kind == session {
		return r.windows == other.windows && r.clients == other.clients && r.grouped == other.grouped
	}
	if r.kind == leaf && r.mark != other.mark {
		return false
	}
	return r.panes == other.panes && r.grouped == other.grouped && (!r.single || r.id == other.id)
}
func (r row) scopeText(key string) string {
	switch key {
	case "ctrl+d":
		return fmt.Sprintf("Detach all %d clients of this session.", r.clients)
	case "ctrl+x":
		switch r.kind {
		case session:
			return fmt.Sprintf("Close this session (%d windows, %d clients).", r.windows, r.clients)
		case window:
			return fmt.Sprintf("Close all %d panes in every linked session.", r.panes)
		case leaf:
			if r.panes == 1 {
				return "Last pane. Also closes the linked window."
			}
			return "Close this pane in every linked session."
		}
	case "split":
		return "Split the selected pane without moving focus."
	case "new-window":
		if r.grouped {
			return "New window in all grouped sessions."
		}
		return "Leave blank for an automatic name."
	case "ctrl+r":
		if r.kind != session {
			return "Shared by all links to this window."
		}
	}
	return ""
}
func (m *model) choices() []choice {
	r := m.selected()
	opts := []choice{{"new-session", "New session"}}
	if r.key == "" {
		return opts
	}
	opts = []choice{{"enter", "Jump"}, {"ctrl+p", "Toggle preview"}, {"ctrl+y", "Details / terminal"}}
	if m.canManageMarker() {
		opts = append(opts, choice{"ctrl+g", "Acknowledge"})
		if m.tab == pending {
			opts = append(opts, choice{"ctrl+s", "Snooze"})
		} else {
			opts = append(opts, choice{"ctrl+o", "Resume"})
		}
	}
	opts = append(opts, choice{"new-session", "New session"}, choice{"new-window", "New window"})
	if r.kind == leaf || r.single {
		opts = append(opts, choice{"split", "Split pane"})
	}
	opts = append(opts, choice{"ctrl+r", "Rename " + r.level()})
	if r.kind == session {
		opts = append(opts, choice{"ctrl+d", "Detach all clients"})
	}
	if !r.hasChildren() {
		if r.running || r.claimed {
			label := "Pin in Active"
			if r.favorite {
				label = "Unpin in Active"
			}
			opts = append(opts, choice{"favorite", label})
		}
		if r.path != "" {
			opts = append(opts, choice{"copy-path", "Copy directory"})
		}
		if m.repo.branch != "" && m.repo.branch != "Detached HEAD" {
			opts = append(opts, choice{"copy-branch", "Copy branch"})
		}
		if ticketKey.MatchString(r.project) {
			opts = append(opts, choice{"copy-ticket", "Copy ticket key"})
		}
	}
	return append(opts, choice{"ctrl+x", "Kill " + r.level()})
}
func (m *model) openAction(key string) {
	if !m.ready || m.err != nil {
		return
	}
	r := m.selected()
	if r.key == "" && key != "ctrl+n" && key != "ctrl+k" {
		m.notice = "Select a target first"
		return
	}
	d := &dialog{target: r, key: key}
	switch key {
	case "ctrl+k":
		d.options = m.choices()
	case "ctrl+n":
		d.key = [...]string{"new-session", "new-window", "split"}[r.kind]
	case "ctrl+d":
		if r.kind != session {
			m.notice = "Select a Workspace session to detach"
			return
		}
	}
	m.overlay = d
}
func (d *dialog) title() string {
	switch d.key {
	case "ctrl+k":
		return "Actions"
	case "ctrl+r":
		return "Rename " + d.target.level()
	case "ctrl+x":
		return "Kill " + d.target.level() + "?"
	case "ctrl+d":
		return "Detach clients?"
	case "new-session":
		return "New session"
	case "new-window":
		return "New window"
	default:
		return "Split pane?"
	}
}
func (d *dialog) editing() bool {
	return d.key == "ctrl+r" || d.key == "new-session" || d.key == "new-window"
}
func (m *model) dialogKey(v tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	d := m.overlay
	d.hover = 0
	k := v.String()
	if k == "esc" || k == "ctrl+k" {
		m.overlay = nil
		return m, nil
	}
	if d.key == "ctrl+k" {
		n := len(d.options)
		switch k {
		case "up", "shift+tab":
			d.index = (d.index + n - 1) % n
		case "down", "tab":
			d.index = (d.index + 1) % n
		case "enter":
			m.overlay = nil
			key := d.options[d.index].key
			switch key {
			case "favorite", "copy-path", "copy-branch", "copy-ticket":
				return m, m.extraAction(key)
			case "enter":
				return m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			case "ctrl+p":
				return m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
			case "ctrl+y":
				return m.Update(tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl})
			case "ctrl+o", "ctrl+g", "ctrl+s":
				return m, m.act(key)
			default:
				m.openAction(key)
			}
		}
		return m, nil
	}
	if d.editing() {
		switch k {
		case "enter":
			d.input = strings.TrimSpace(d.input)
			if (d.input == "" && d.key != "new-window") || strings.HasPrefix(d.input, "-") || strings.Contains(d.input, ";") {
				m.notice = "Enter a name without a leading dash or semicolon"
				return m, nil
			}
		case "ctrl+u":
			d.input = ""
			return m, nil
		case "backspace", "ctrl+h":
			rs := []rune(d.input)
			if len(rs) > 0 {
				d.input = string(rs[:len(rs)-1])
			}
			return m, nil
		default:
			if v.Text != "" && v.Mod&tea.ModAlt == 0 && len(d.input) < 512 {
				d.input += safe(v.Text)
			}
			return m, nil
		}
	} else if k != "y" {
		if k == "n" {
			m.overlay = nil
		}
		return m, nil
	}
	m.overlay = nil
	m.busy = true
	m.epoch++
	tab := m.tab
	return m, func() tea.Msg { return d.execute(tab) }
}

func (d dialog) execute(tab int) result {
	r := d.target
	if d.key != "new-session" {
		data := load()
		if data.err != nil {
			return result("Cannot verify target")
		}
		found := false
		for _, candidate := range rows(data.panes, tab, "", nil) {
			if r.sameTarget(candidate) {
				found = true
				break
			}
		}
		if !found {
			return result("Target changed · action cancelled")
		}
	}
	// Always pass names as arguments. No shell, display names or indexes in targets.
	var args []string
	switch d.key {
	case "new-session":
		args = []string{"new-session", "-d", "-s", d.input}
	case "new-window":
		args = []string{"new-window", "-d", "-t", r.session + ":"}
		if d.input != "" {
			args = append(args, "-n", d.input)
		}
	case "split":
		args = []string{"split-window", "-d", "-t", r.target()}
	case "ctrl+d":
		args = []string{"detach-client", "-s", r.session}
	case "ctrl+x":
		target := r.destination()
		if r.kind == session {
			target = r.session
		}
		args = []string{"kill-" + r.level(), "-t", target}
	case "ctrl+r":
		if r.kind == leaf {
			args = []string{"set-option", "-p", "-t", r.target(), "@pane_name", d.input, ";", "select-pane", "-t", r.target(), "-T", d.input}
		} else if r.kind == session {
			args = []string{"rename-session", "-t", r.session, d.input}
		} else {
			args = []string{"rename-window", "-t", r.destination(), d.input}
		}
	default:
		return result("Unknown action")
	}
	if _, err := tm(args...); err != nil {
		return result(args[0] + " failed · check name or target")
	}
	return result(args[0] + " complete")
}
