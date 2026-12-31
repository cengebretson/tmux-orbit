package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
)

const (
	readyGroup overviewSection = iota
	reviewGroup
	activeGroup
	keepGroup
	protectedGroup
	checkingGroup
)

var treeGroups = [...]struct{ name, color string }{
	{"Ready to remove", green}, {"Review", peach}, {"Active", sapphire}, {"Keep", red}, {"Protected", muted}, {"Checking", muted},
}

func (m *model) treeView() bool { return m.tab == pulls && m.trees.active }
func (m *model) treeMode() int {
	if m.trees.unified {
		return 2
	}
	if m.trees.branchMode {
		return 1
	}
	return 0
}
func (m *model) treeName() string {
	if m.trees.unified {
		return "Cleanup"
	}
	if m.trees.branchMode {
		return "Branches"
	}
	return "Worktrees"
}
func (r row) assessmentGroup() (overviewSection, string) {
	t := r.tree
	switch {
	case t.blocked == "Checking…":
		return checkingGroup, "Files…"
	case t.protected:
		return protectedGroup, "Protected"
	case t.prMatch != "" && t.open != 0:
		return activeGroup, t.prLabel()
	case t.activity != "":
		return activeGroup, t.activity
	case t.dirty && t.workerMatch:
		return reviewGroup, "MSW copy"
	case t.dirty:
		return keepGroup, "Local changes"
	case t.ahead > 0 && !t.eligible():
		return keepGroup, fmt.Sprintf("%d ahead", t.ahead)
	case t.pendingCheck == "" && t.localOnly && !t.eligible() && t.merged == 0 && t.open == 0 && r.pr == nil:
		return keepGroup, "Local tip"
	case t.blocked == "In use or unavailable":
		return activeGroup, "Check pane"
	case t.blocked != "" && t.ignored == "":
		return keepGroup, t.blocked
	case r.id != "":
		return activeGroup, "In use"
	case t.branchOnly && t.checkedPath != "":
		return activeGroup, "Checked out"
	case r.pr != nil:
		return activeGroup, fmt.Sprintf("PR #%d", r.pr.Number)
	case t.open != 0:
		return activeGroup, fmt.Sprintf("PR #%d", t.open)
	case t.archiveOnly() && t.eligible():
		return readyGroup, "Archive"
	case t.retainLocal() && t.eligible():
		return readyGroup, "Local commits"
	case t.checkoutOnly() && t.eligible():
		return readyGroup, "Checkout only"
	case t.plan.uniqueEnv:
		return keepGroup, "Local config"
	case r.inspectFiles():
		if t.hasMedia() {
			return reviewGroup, "Media"
		}
		return reviewGroup, "Check files"
	case t.ignoredClass() == "config":
		if t.merged > 0 {
			return keepGroup, fmt.Sprintf("#%d · config", t.merged)
		}
		return keepGroup, "Local config"
	case t.eligible() && t.branchOnly:
		return readyGroup, "Delete"
	case t.eligible():
		return readyGroup, t.evidence()
	case t.ignoredClass() == "generated?":
		return reviewGroup, "Generated?"
	case t.ignored != "":
		if t.merged != 0 {
			return reviewGroup, fmt.Sprintf("#%d · ignored", t.merged)
		}
		return reviewGroup, "Ignored files"
	case t.pendingCheck != "":
		return checkingGroup, t.pendingCheck
	case t.merged > 0 && t.remoteHead == "":
		return reviewGroup, "Remote unknown"
	case t.merged > 0 && t.remoteHead != "gone" && t.remoteHead != t.head:
		return reviewGroup, "Tip changed"
	case t.matchedChanges:
		return reviewGroup, "Files match"
	case t.merged > 0:
		return reviewGroup, "Check ancestry"
	case t.orphan:
		return reviewGroup, "Upstream gone"
	case t.verification != "":
		return reviewGroup, "Unverified"
	case !t.verified:
		return reviewGroup, "Not verified"
	default:
		return reviewGroup, "No merge"
	}
}

// Inspection is a read-only shortcut. Never infer eligibility from it.
func (t worktree) hasMedia() bool {
	for _, name := range strings.Split(t.ignored, "\x00") {
		for _, part := range strings.Split(strings.ToLower(name), "/") {
			if part == "media" || part == "uploads" {
				return true
			}
		}
	}
	return false
}

func (r row) inspectFiles() bool {
	return r.hasIgnoredMerge() && !r.tree.plan.uniqueEnv && !r.tree.ignoredOK && (r.tree.integrated || r.tree.matchedChanges)
}

func (r row) inspectMerged() bool {
	return r.section != readyGroup && r.hasIgnoredMerge()
}

func (r row) hasIgnoredMerge() bool {
	t := r.tree
	return !t.branchOnly && t.verified && t.merged > 0 && !t.dirty && t.ignored != "" &&
		t.blocked == "Ignored files" && !t.protected && t.open == 0 && r.pr == nil && r.id == "" && t.ahead == 0
}

func (r row) treeMatches(terms []string, now time.Time) bool {
	t := r.tree
	hay := ""
	for _, term := range terms {
		token, neg := strings.CutPrefix(term, "!")
		var match bool
		switch token {
		case "#pr":
			match = t.open != 0 || r.pr != nil
		case "#runtime":
			match = t.activity != "" || r.id != ""
		case "#safe":
			match = r.section == readyGroup
		case "#manual":
			match = r.section == readyGroup && t.retainLocal()
		case "#contained":
			match = t.contained()
		case "#delete":
			match = r.section == readyGroup && t.branchOnly && !t.archiveOnly()
		case "#media":
			match = t.hasMedia()
		case "#archive":
			match = r.section == readyGroup && t.archiveOnly()
		case "#checkout":
			match = r.section == readyGroup && t.checkoutOnly()
		case "#files":
			match = r.inspectFiles()
		case "#inspect":
			match = r.inspectMerged()
		case "#review":
			match = r.section == reviewGroup
		case "#inuse":
			match = r.section == activeGroup
		case "#keep":
			match = r.section == keepGroup
		case "#protected":
			match = r.section == protectedGroup
		case "#generated":
			match = t.ignoredClass() == "generated?"
		case "#config":
			match = t.ignoredClass() == "config"
		case "#rewritten":
			match = t.matchedChanges
		case "#merged":
			match = t.merged > 0
		case "#dirty":
			match = t.dirty
		case "#ignored":
			match = t.ignored != ""
		case "#unpushed":
			match = t.ahead > 0 || t.localOnly
		case "#orphan":
			match = t.orphan
		case "#active":
			match = t.activity != "" || r.id != "" || r.pr != nil || t.open > 0 || t.branchOnly && t.checkedPath != ""
		case "#stale":
			match = t.stale(now)
		default:
			if hay == "" {
				hay = strings.ToLower(strings.Join([]string{t.path, t.checkedPath, t.branch, t.repo, t.root, r.summary, treeGroups[r.section].name, r.sname, r.wname}, " "))
			}
			match = strings.Contains(hay, token)
		}
		if match == neg {
			return false
		}
	}
	return true
}

func (m *model) assessedRow(t *worktree) row {
	r := row{tree: t, key: "tree:" + t.path, kind: leaf}
	if t.branchOnly {
		r.key = "branch:" + t.root + "\x00" + t.branch
	}
	path := first(t.path, t.checkedPath)
	if path != "" {
		for _, p := range m.ps {
			if inTree(p.directory(), path) && (r.id == "" || p.agentRank() > r.agentRank()) {
				r.pane = p
			}
		}
	}
	r.pr = m.checkoutPull(checkout{t.repo, t.branch})
	if t.open != 0 && r.pr == nil && t.prMatch != "Multiple PRs" && t.prMatch != "PR base" {
		for i := range m.pr.items {
			p := &m.pr.items[i]
			if strings.EqualFold(p.Repository, t.repo) && p.Number == t.open {
				r.pr = p
				break
			}
		}
	}
	r.section, r.summary = r.assessmentGroup()
	if h, ok := m.cachedAssessment(t); ok {
		switch {
		case r.id != "":
			r.section, r.summary = activeGroup, "In use"
		case r.pr != nil:
			r.section, r.summary = activeGroup, fmt.Sprintf("PR #%d", r.pr.Number)
		default:
			r.section, r.summary = h.Section, "~ "+h.Label
		}
	}
	return r
}

func (m *model) treeRows(q string) []row {
	// A bare filter prefix reveals the toolbar without filtering or unfolding groups.
	if q == "#" {
		q = ""
	}
	items := m.trees.items
	if m.trees.unified {
		items = slices.Clone(items)
		seen := map[string]bool{}
		for _, item := range items {
			seen[item.path] = true
		}
		for _, b := range m.trees.branches {
			if b.checkedPath == "" || !seen[b.checkedPath] {
				items = append(items, b)
			}
		}
	} else if m.trees.branchMode {
		items = m.trees.branches
	}
	terms := strings.Fields(strings.ToLower(q))
	var groups [len(treeGroups)][]row
	var summary cleanupSummary
	var paths []string
	for i := range items {
		t := &items[i]
		r := m.assessedRow(t)
		if m.trees.unified && r.section == readyGroup && !t.branchOnly {
			if !t.retainLocal() && !m.trees.loading {
				r.summary = "Remove tree"
			}
			summary.removals++
		}
		if t.open != 0 || r.pr != nil {
			summary.prRows++
		}
		if t.prMatch == "Exact head" {
			summary.exact++
		}
		if t.prMatch == "Ahead of PR" {
			summary.ahead++
		}
		if t.activity != "" || r.id != "" {
			summary.runtime++
		}
		summary.counts[r.section]++
		if r.section == readyGroup && t.retainLocal() {
			summary.manual++
		}
		if r.section == readyGroup && t.archiveOnly() {
			summary.archives++
		}
		if r.inspectFiles() {
			summary.files++
		}
		if r.section == keepGroup && t.dirty {
			summary.dirty++
		}
		if r.inspectMerged() {
			summary.inspect++
		}
		if r.section == readyGroup && !t.branchOnly {
			paths = append(paths, t.path)
		}
		if r.treeMatches(terms, m.now) {
			groups[r.section] = append(groups[r.section], r)
		}
	}
	summary.paths = strings.Join(paths, "\x00")
	m.trees.summary = summary
	var rows []row
	for section, g := range groups {
		if len(g) == 0 {
			continue
		}
		if m.trees.folded[m.treeMode()][section] && q == "" {
			rows = append(rows, row{key: fmt.Sprintf("tree-group:%d", section), section: overviewSection(section), folded: true, count: len(g)})
			continue
		}
		slices.SortStableFunc(g, func(a, b row) int {
			if a.section == readyGroup && a.tree.archiveOnly() != b.tree.archiveOnly() {
				if a.tree.archiveOnly() {
					return 1
				}
				return -1
			}
			if a.section == readyGroup && a.tree.branchOnly != b.tree.branchOnly {
				if a.tree.branchOnly {
					return 1
				}
				return -1
			}
			if a.inspectFiles() && b.inspectFiles() && a.tree.hasMedia() != b.tree.hasMedia() {
				if a.tree.hasMedia() {
					return 1
				}
				return -1
			}
			if a.inspectFiles() != b.inspectFiles() {
				if a.inspectFiles() {
					return -1
				}
				return 1
			}
			if a.inspectMerged() != b.inspectMerged() {
				if a.inspectMerged() {
					return -1
				}
				return 1
			}
			return strings.Compare(a.tree.branch, b.tree.branch)
		})
		rows = append(rows, g...)
	}
	return rows
}

func (m *model) foldPullGroup(i int, fold bool) {
	if i < 0 || i >= len(m.list) || m.cur().input.Value() != "" {
		return
	}
	section := m.list[i].section
	if m.treeView() {
		m.trees.folded[m.treeMode()][section] = fold
	} else {
		m.pr.folded[section] = fold
	}
	m.rebuild()
	for j, r := range m.list {
		if r.section == section {
			m.move(j)
			break
		}
	}
	m.offset = 0
}

func (m *model) treeLine(r row, w int, on bool, shared string) string {
	t := r.tree
	bg := mantle
	if on {
		bg = surface
	} else if m.hoverKey == r.key {
		bg = tint(blue)
	}
	marker := " "
	if m.trees.run == nil && !m.trees.loading && m.trees.marks != nil {
		marker = "   "
		if m.markable(r) {
			marker = "[ ]"
			if _, ok := m.trees.marks[r.key]; ok {
				marker = "[x]"
			}
		}
	}
	left := paint(marker, green, bg, on)
	if shared == "" && w >= 60 {
		left += paint(padded(safe(filepath.Base(first(t.repo, t.root))), min(16, w/5))+"  ", muted, bg, false)
	}
	branch := safe(first(t.branch, filepath.Base(t.path)))
	if prefix, rest, ok := strings.Cut(branch, "/"); ok && (prefix == "feature" || prefix == "fix" || prefix == "bugfix" || prefix == "chore") {
		branch = rest
	}
	if ticket := issuePattern.FindString(branch); ticket != "" && strings.HasPrefix(branch, ticket) {
		left += paint(strings.ToUpper(ticket)+"  ", lavender, bg, on)
		branch = strings.ReplaceAll(strings.TrimLeft(branch[len(ticket):], "-_/"), "-", " ")
	}
	left += paint(branch, text, bg, on)
	color := treeGroups[r.section].color
	right := paint("  ", text, bg, false) + m.listStatus(r.summary, color, bg, false)
	if w >= 54 {
		right += paint(fmt.Sprintf(" %5s", m.elapsed(t.committed)), muted, bg, false)
	}
	return m.roundedRow(pair(left, right, w-2, bg), bg, mantle)
}

func ignoredKind(name string) string {
	generated := false
	for _, part := range strings.Split(strings.ToLower(filepath.ToSlash(name)), "/") {
		switch part {
		case ".vite", "node_modules", ".venv", "__pycache__", ".pytest_cache", ".cache", "dist", "build", "coverage", "target":
			generated = true
		}
		if strings.HasPrefix(part, ".env") || strings.HasSuffix(part, ".pem") || strings.HasSuffix(part, ".key") || strings.HasSuffix(part, ".p12") || strings.HasSuffix(part, ".crt") || part == ".npmrc" || part == ".ssh" || part == ".aws" {
			return "config"
		}
	}
	if generated || disposableMatch(name, defaultDisposable) {
		return "generated?"
	}
	return "review"
}

func (t worktree) ignoredClass() string {
	if t.plan.blockedPath != "" {
		return ignoredKind(t.plan.blockedPath)
	}
	if t.ignoredOK {
		return "verified"
	}
	if t.ignored == "" {
		return ""
	}
	kind := "generated?"
	for _, name := range strings.Split(t.ignored, "\x00") {
		switch ignoredKind(name) {
		case "config":
			return "config"
		case "review":
			kind = "review"
		}
	}
	return kind
}

func (m *model) treeDetails(r row, w, h int) []string {
	t := r.tree
	var lines []string
	add := func(s, color string, bold bool) {
		for _, part := range strings.Split(ansi.Wrap(safe(s), max(1, w-4), ""), "\n") {
			lines = append(lines, fill(paint("  "+part, color, mantle, bold), w, mantle))
		}
	}
	field := func(key, value string) {
		if value != "" {
			add(fmt.Sprintf("%-11s%s", key, value), text, false)
		}
	}
	add(treeGroups[r.section].name+"  ·  "+r.summary, treeGroups[r.section].color, true)
	add(first(t.branch, "Detached HEAD"), lavender, true)
	if hint, ok := m.cachedAssessment(t); ok && r.id == "" && r.pr == nil {
		add("Cached at "+hint.At.Local().Format("15:04")+" · Checking now…", muted, false)
		return padTreeDetails(lines, w, h)
	}
	add("", text, false)
	if t.activity != "" {
		field("Runtime", t.activity)
		field("Containers", t.names)
		field("Ports", t.ports)
		if t.canStop() {
			field("Action", "Ctrl-K · Stop stack")
		}
	}
	if !t.fileCheck.IsZero() {
		field("Files", "Checked at "+t.fileCheck.Local().Format("15:04")+" · F8 to refresh")
	}
	field("Git marker", t.marker)
	field("PR match", t.prMatch)
	m.safetyChecks(r, add)
	if t.prMatch == "Multiple PRs" {
		field("Open PR", "Multiple matches")
	} else if r.pr != nil {
		field("Open PR", fmt.Sprintf("#%d · %s", r.pr.Number, r.pr.Title))
	} else if t.open != 0 {
		field("Open PR", fmt.Sprintf("#%d", t.open))
	}
	if t.merged > 0 && !t.integrated && !t.matchedChanges && t.pendingCheck == "" {
		field("Verify", "Refresh origin/"+t.base+" and check for a squash or rebase merge")
	}
	up := first(t.upstream, "No tracking branch")
	if t.orphan {
		up += " · gone"
	} else if t.ahead > 0 {
		up += fmt.Sprintf(" · %d ahead", t.ahead)
	} else if t.upstream != "" {
		up += " · no commits ahead"
	}
	field("Upstream", up)
	if t.branchOnly {
		field("Checkout", t.checkedPath)
	}
	if r.id != "" {
		field("Pane", m.previewLocation(r.pane, 0))
		field("Agent", m.agentLabel(r.pane))
		if events := r.retainedEvents(); len(events) > 0 {
			field("Pane event", m.elapsed(events[0].at)+" ago")
		}
	}
	if t.headMoved > 0 {
		field("HEAD moved", m.elapsed(t.headMoved)+" ago")
	}
	field("Commit", ansi.Truncate(t.head, 12, ""))
	if t.committed > 0 {
		field("Last commit", time.Unix(t.committed, 0).Local().Format("2006-01-02")+" · "+m.elapsed(t.committed)+" ago")
	}
	field("Path", first(t.path, t.root))
	add("", text, false)
	if t.ignored != "" {
		paths := strings.Split(t.ignored, "\x00")
		slices.SortStableFunc(paths, func(a, b string) int {
			if (ignoredKind(a) == "config") != (ignoredKind(b) == "config") {
				if ignoredKind(a) == "config" {
					return -1
				}
				return 1
			}
			return 0
		})
		add("", text, false)
		add(fmt.Sprintf("IGNORED FILES  %d", len(paths)), peach, true)
		for i, path := range paths {
			if i == 100 {
				add(fmt.Sprintf("… %d more", len(paths)-i), muted, false)
				break
			}
			label := ignoredKind(path)
			if path == t.plan.blockedPath {
				label = "Inspect"
			} else if t.ignoredOK && label == "config" {
				label = "Duplicate"
			}
			field(label, strings.TrimSpace(path+"  "+m.trees.ignoredSizes[t.path][path]))
		}
	}
	return padTreeDetails(lines, w, h)
}

func padTreeDetails(lines []string, w, h int) []string {
	for len(lines) < h {
		lines = append(lines, fill("", w, mantle))
	}
	return lines
}
