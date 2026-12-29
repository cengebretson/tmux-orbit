package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/sahilm/fuzzy"
)

type choice struct{ key, title string }
type dialog struct {
	doctor              *doctorPanel
	history             []cleanupReceipt
	historyIndex        int
	parent              *dialog
	estimates           map[string]int64
	details, bundle     bool
	records, allRecords []recovery
	confirm             bool
	targets             []worktree
	size                string
	target              row
	project             *pullRequest
	members             map[string]ownershipID
	key, input          string
	all, options        []choice
	filter              textinput.Model
	index               int
	hover               int // one-based, zero when the pointer is outside the options
}

func (r row) level() string { return [...]string{"session", "window", "pane"}[r.kind] }

// Keep the original row for refresh checks. Resolve rename scope only for
// presentation and dispatch, using tmux's pane count even during search.
func (r row) actionTarget(key string) row {
	switch key {
	case "ctrl+r":
		if r.kind == leaf && r.panes == 1 {
			r.kind = window
		}
	case "rename-pane":
		r.kind = leaf
	}
	return r
}

func (r row) displayName() string {
	if r.tree != nil {
		return safe(first(r.tree.branch, r.tree.path))
	}
	if r.pr != nil {
		return safe(r.key)
	}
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
	return name
}

// The visible tree may hide panes through search or folding. Capture the
// entire target from the snapshot, independent of row order.
func (r row) members(ps []pane) map[string]ownershipID {
	members := make(map[string]ownershipID)
	for _, p := range ps {
		if p.session == r.session && (r.kind == session || p.window == r.window) {
			members[p.id] = p.ownership
		}
	}
	return members
}

func (d *dialog) current(r row, ps []pane) bool {
	// Workspace-wide reports are independent of the selected row.
	if d.key == "tree-receipt" || d.key == "doctor" {
		return true
	}
	// The palette caches the pin label and available copy actions.
	if d.key == "ctrl+k" && (d.target.favorite != r.favorite || d.target.directory() != r.directory()) {
		return false
	}
	return d.target.sameTarget(r) && (d.members == nil || maps.Equal(d.members, r.members(ps)))
}

// A refresh may move the cursor to a neighbor. A dialog never follows it.
func (r row) sameTarget(other row) bool {
	if r.cleanup != nil && (other.cleanup == nil || *r.cleanup != *other.cleanup) {
		return false
	}
	if r.pr != nil && (other.pr == nil || r.pr.URL != other.pr.URL || r.pr.Jira.URL != other.pr.Jira.URL || r.pr.HeadOID != other.pr.HeadOID) {
		return false
	}
	if r.tree != nil && (other.tree == nil || *r.tree != *other.tree || r.section != other.section) {
		return false
	}
	if r.key != other.key || r.kind != other.kind || r.destination() != other.destination() || r.displayName() != other.displayName() {
		return false
	}
	if r.kind == session {
		return r.windows == other.windows && r.clients == other.clients && r.grouped == other.grouped
	}
	if r.kind == leaf && (r.mark != other.mark || r.ownership != other.ownership) {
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
	case "ctrl+r", "rename-pane":
		if r.kind != session {
			return "Shared by all links to this window."
		}
	}
	return ""
}
func (r row) createAction() string {
	return [...]string{"new-session", "new-window", "split"}[r.kind]
}

func (m *model) choices() []choice {
	opts := m.contextChoices()
	doctor := choice{"doctor", "Orbit Doctor · Check setup"}
	i := len(opts)
	for j, c := range opts {
		if c.group() == doctor.group() {
			i = j + 1
			continue
		}
		if c.group().name == "Danger zone" {
			i = min(i, j)
			break
		}
	}
	return slices.Insert(opts, i, doctor)
}

func (m *model) contextChoices() []choice {
	if m.tab == overview && m.selected().overviewItem() {
		return m.overviewChoices(m.selected())
	}
	if m.treeView() {
		return m.treeChoices()
	}
	if m.tab == pulls {
		return append(m.pullChoices(), choice{"tree-unified", "Open Cleanup"})
	}
	opts := m.targetChoices()
	if backTarget(m.ps, m.previous) != "" {
		opts = slices.Insert(opts, min(1, len(opts)), choice{"back", "Jump back"})
	}
	return opts
}

func (m *model) targetChoices() []choice {
	r := m.selected()
	opts := []choice{{"new-session", "New session"}}
	if r.key == "" {
		return opts
	}
	preview, mode := "Show preview", "View terminal"
	if m.preview {
		preview = "Hide preview"
	}
	if !m.preview && m.terminal {
		preview = "Show terminal"
	}
	if m.saved != nil {
		preview = "Restore layout"
	}
	if m.terminal {
		mode = "View details"
	}
	opts = []choice{{"enter", "Jump"}, {"ctrl+p", preview}}
	if !r.hasChildren() || m.terminal {
		opts = append(opts, choice{"ctrl+y", mode})
	}
	if m.tab == overview && r.section == away {
		return opts
	}
	opts = append(opts, m.projectActions(r)...)
	if m.canManageMarker() && r.mark.id != "" {
		opts = append(opts, choice{"ctrl+g", "Acknowledge"})

	}
	opts = append(opts, choice{"new-session", "New session"}, choice{"new-window", "New window"})
	if r.kind == leaf || r.single {
		opts = append(opts, choice{"split", "Split pane"})
	}
	opts = append(opts, choice{"ctrl+r", "Rename " + r.actionTarget("ctrl+r").level()})
	if r.panes == 1 && r.kind != session {
		opts = append(opts, choice{"rename-pane", "Rename pane"})
	}
	if !r.hasChildren() {
		if r.running || r.claimed {
			label := "Pin in Agents"
			if r.favorite {
				label = "Unpin in Agents"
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
	if r.kind == session && r.clients > 0 {
		opts = append(opts, choice{"ctrl+d", "Detach all clients"})
	}
	return append(opts, choice{"ctrl+x", "Kill " + r.level()})
}
func (m *model) openAction(key string) {
	if !m.ready || m.err != nil {
		return
	}
	r := m.selected()
	if m.tab == overview && (r.section == away || r.overviewItem()) && key != "ctrl+k" {
		m.notice = "Select a live row to manage it"
		return
	}
	if r.key == "" && key != "ctrl+n" && key != "ctrl+k" {
		m.notice = "Select a target first"
		return
	}
	d := &dialog{target: r, key: key}
	if r.kind != leaf && (key == "ctrl+x" || key == "ctrl+k") {
		d.members = r.members(m.ps)
	}
	switch key {
	case "ctrl+k":
		d.project = m.panePull(r)
		d.all = m.choices()
		d.options = d.all
		d.filter = textinput.New()
		d.filter.SetVirtualCursor(false)
		d.filter.CharLimit = 128
		d.filter.Focus()
	case "ctrl+n":
		d.key = r.createAction()
	case "ctrl+d":
		if r.kind != session {
			m.notice = "Select a session to detach"
			return
		}
		if r.clients == 0 {
			m.notice = "No attached clients"
			return
		}
	}
	m.overlay = d
}
func (d *dialog) title() string {
	switch d.key {
	case "tree-local-archive":
		return "Archive unpublished branch?"
	case "tree-stop":
		return "Stop this stack? Keep checkout"
	case "tree-backup":
		return "Back up working files locally?"
	case "tree-branch":
		if d.target.tree != nil && d.target.tree.archiveOnly() {
			return "Archive branch and keep commits?"
		}
		return "Delete local branch?"
	case "tree-remove":
		return "Remove worktree and keep branch?"
	case "tree-delete":
		return "Remove worktree AND local branch?"
	case "ctrl+k":
		return "Actions"
	case "ctrl+r", "rename-pane":
		return "Rename " + d.target.actionTarget(d.key).level()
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
	return d.key == "ctrl+r" || d.key == "rename-pane" || d.key == "new-session" || d.key == "new-window"
}
func (d *dialog) filterActions(msg tea.Msg) {
	before := d.filter.Value()
	d.filter, _ = d.filter.Update(msg)
	if before == d.filter.Value() {
		return
	}
	d.index, d.hover = 0, 0
	query := strings.TrimSpace(d.filter.Value())
	if query == "" {
		d.options = d.all
		return
	}
	labels := make([]string, len(d.all))
	for i, option := range d.all {
		labels[i] = option.title
	}
	d.options = nil
	for _, hit := range fuzzy.Find(query, labels) {
		d.options = append(d.options, d.all[hit.Index])
	}
}

func (m *model) dialogKey(v tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	d := m.overlay
	d.hover = 0
	k := v.String()
	if k == "esc" && d.confirm && d.key == "tree-recovery" {
		d.confirm = false
		return m, nil
	}
	if k == "esc" && d.parent != nil {
		m.overlay = d.parent
		return m, nil
	}
	if k == "esc" && d.key == "tree-receipt" && d.details {
		d.details = false
		d.index = d.historyIndex
		d.input = ""
		d.size = fmt.Sprintf("Cleanup history · %d", len(d.history))
		return m, nil
	}
	if k == "esc" || k == "ctrl+k" {
		m.overlay = nil
		return m, nil
	}
	if d.key == "tree-recovery" && !d.confirm && len(d.allRecords) > 0 {
		switch {
		case k == "backspace" || k == "ctrl+h":
			if r := []rune(d.input); len(r) > 0 {
				d.filterRecovery(string(r[:len(r)-1]))
			}
		case k == "ctrl+u":
			d.filterRecovery("")
		case v.Text != "" && k != "enter" && v.Mod&(tea.ModCtrl|tea.ModAlt) == 0:
			d.filterRecovery(d.input + v.Text)
		}
	}
	if d.key == "doctor" {
		return m, m.doctorKey(d, k)
	}
	if d.reportPanel() {
		return m, m.recoveryKey(d, k)
	}
	if d.key == "tree-audit" {
		return m, m.auditKey(d, k)
	}
	if d.key == "tree-bulk" {
		return m, m.bulkKey(d, k)
	}
	if d.key == "ctrl+k" {
		n := len(d.options)
		if n == 0 && (k == "enter" || k == "up" || k == "down" || k == "tab" || k == "shift+tab") {
			return m, nil
		}
		switch k {
		case "up", "shift+tab":
			d.index = (d.index + n - 1) % n
		case "down", "tab":
			d.index = (d.index + 1) % n
		case "enter":
			m.overlay = nil
			key := d.options[d.index].key
			if strings.HasPrefix(key, "tree-") {
				return m, m.treeAction(key)
			}
			if strings.HasPrefix(key, "pr-") {
				if m.tab != pulls && d.project != nil {
					p := m.panePull(m.selected())
					if p == nil || p.Number != d.project.Number || p.Repository != d.project.Repository || p.headCheckout() != d.project.headCheckout() || p.URL != d.project.URL || p.Jira.URL != d.project.Jira.URL {
						m.notice = "Project changed · reopen actions"
						return m, nil
					}
				}
				return m, m.pullAction(key)
			}
			switch key {
			case "doctor":
				return m, m.openDoctor()
			case "review-trees", "review-branches":
				return m, m.openCandidates(key == "review-branches")
			case "back":
				return m.Update(tea.KeyPressMsg{Code: tea.KeyF5})
			case "favorite", "copy-path", "copy-branch", "copy-ticket":
				return m, m.extraAction(key)
			case "enter":
				return m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			case "ctrl+p":
				return m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
			case "ctrl+y":
				return m.Update(tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl})
			case "ctrl+g":
				return m, m.acknowledge()
			default:
				m.openAction(key)
			}
		case "ctrl+u":
			d.filter.Reset()
			d.options, d.index = d.all, 0
		case " ", "space":
			v.Text = " "
			d.filterActions(v)
		case "left", "right", "home", "end", "delete", "backspace", "ctrl+h", "ctrl+w", "ctrl+left", "ctrl+right":
			d.filterActions(v)
		default:
			if v.Text != "" && v.Mod&(tea.ModCtrl|tea.ModAlt) == 0 {
				d.filterActions(v)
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
	if treeRemoval(d.key) {
		if !m.treeView() || m.err != nil || m.trees.loading || !d.current(m.selected(), m.ps) || d.target.tree == nil || (d.key != "tree-local-archive" && d.key != "tree-stop" && d.key != "tree-backup" && d.target.section != readyGroup) || !d.treeFits(m.innerWidth(), m.bodyHeight()) {
			m.notice = "Cleanup cancelled · check target or enlarge panel"
			return m, nil
		}
		target := *d.target.tree
		if d.key == "tree-local-archive" || d.key == "tree-stop" || d.key == "tree-backup" {
			return m, m.startCleanup(bulkRun{targets: []worktree{target}, extra: d.key})
		}
		return m, m.startCleanup(bulkRun{targets: []worktree{target}, deleteBranch: d.key == "tree-delete"})
	}
	m.busy = true
	m.epoch++
	tab, query := m.tab, m.cur().input.Value()
	return m, func() tea.Msg { return d.execute(tab, query) }
}

func (d dialog) execute(tab int, query string) result {
	r := d.target
	if d.key != "new-session" {
		data := load()
		if data.err != nil {
			return result("Cannot verify target")
		}
		found := false
		for _, candidate := range rows(data.panes, tab, query, nil) {
			if d.current(candidate, data.panes) {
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
	case "ctrl+r", "rename-pane":
		r = r.actionTarget(d.key)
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
