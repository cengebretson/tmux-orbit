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
)

var treeGroups = [...]struct{ name, color string }{
	{"Ready to remove", green}, {"Review", peach}, {"Active", sapphire}, {"Keep", red}, {"Protected", muted},
}

func (m *model) treeView() bool { return m.tab == pulls && m.trees.active }
func (m *model) treeMode() int {
	if m.trees.branchMode {
		return 1
	}
	return 0
}
func (m *model) treeName() string {
	if m.trees.branchMode {
		return "Branches"
	}
	return "Worktrees"
}
func (r row) assessmentGroup() (overviewSection, string) {
	t := r.tree
	switch {
	case t.blocked == "Checking…":
		return reviewGroup, t.blocked
	case t.protected:
		return protectedGroup, "Protected"
	case t.dirty:
		return keepGroup, "Local changes"
	case t.ahead > 0:
		return keepGroup, fmt.Sprintf("%d ahead", t.ahead)
	case t.localOnly && t.merged == 0 && t.open == 0 && r.pr == nil:
		return keepGroup, "Local tip"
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
	case t.eligible():
		return readyGroup, fmt.Sprintf("Merged #%d", t.merged)
	case t.ignored != "":
		if t.merged != 0 {
			return reviewGroup, fmt.Sprintf("#%d · ignored", t.merged)
		}
		return reviewGroup, "Ignored files"
	case t.merged > 0 && t.remoteHead == "":
		return reviewGroup, "Remote unknown"
	case t.merged > 0 && t.remoteHead != "gone" && t.remoteHead != t.head:
		return reviewGroup, "Tip changed"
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

func (r row) treeMatches(terms []string, now time.Time) bool {
	t := r.tree
	hay := ""
	for _, term := range terms {
		token, neg := strings.CutPrefix(term, "!")
		var match bool
		switch token {
		case "#safe":
			match = r.section == readyGroup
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
			match = r.id != "" || r.pr != nil || t.open > 0 || t.branchOnly && t.checkedPath != ""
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
	r.section, r.summary = r.assessmentGroup()
	if m.trees.loading && r.section == readyGroup {
		r.section, r.summary = reviewGroup, "Checking…"
	}
	return r
}

func (m *model) treeRows(q string) []row {
	items := m.trees.items
	if m.trees.branchMode {
		items = m.trees.branches
	}
	terms := strings.Fields(strings.ToLower(q))
	var groups [len(treeGroups)][]row
	for i := range items {
		t := &items[i]
		r := m.assessedRow(t)
		if r.treeMatches(terms, m.now) {
			groups[r.section] = append(groups[r.section], r)
		}
	}
	var rows []row
	for section, g := range groups {
		if len(g) == 0 {
			continue
		}
		if m.trees.folded[m.treeMode()][section] && q == "" {
			rows = append(rows, row{key: fmt.Sprintf("tree-group:%d", section), section: overviewSection(section), folded: true, count: len(g)})
			continue
		}
		slices.SortStableFunc(g, func(a, b row) int { return strings.Compare(a.tree.branch, b.tree.branch) })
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
	if m.trees.marks != nil {
		marker = "   "
		if r.section == readyGroup {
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
	right := paint("  ", text, bg, false) + m.pill(r.summary, color, tint(color), bg)
	if w >= 54 {
		right += paint(fmt.Sprintf(" %5s", m.elapsed(t.committed)), muted, bg, false)
	}
	return m.roundedRow(pair(left, right, w-2, bg), bg, mantle)
}

func ignoredKind(name string) string {
	for _, part := range strings.Split(filepath.ToSlash(name), "/") {
		switch part {
		case "node_modules", ".venv", "__pycache__", ".pytest_cache", ".cache", "dist", "build", "coverage", "target":
			return "generated?"
		}
		if strings.HasPrefix(part, ".env") || strings.HasSuffix(part, ".pem") || strings.HasSuffix(part, ".key") {
			return "config"
		}
	}
	return "review"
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
	add("", text, false)
	merge := first(t.verification, "Unverified")
	switch {
	case r.pr != nil:
		merge = fmt.Sprintf("Open #%d · %s", r.pr.Number, r.pr.Title)
	case t.open != 0:
		merge = fmt.Sprintf("Open #%d", t.open)
	case t.merged != 0:
		merge = fmt.Sprintf("Merged #%d · exact tip", t.merged)
	case t.verified:
		merge = "No matching merge"
	}
	field("PR", merge)
	if t.merged != 0 {
		if t.integrated {
			field("Ancestry", "In origin/"+t.base)
		} else {
			field("Ancestry", "Not confirmed in origin/"+t.base+" · check squash or refresh Git refs")
		}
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
	switch t.remoteHead {
	case "gone":
		field("Remote", "Branch absent on GitHub")
	case "":
	case t.head:
		field("Remote", "Same tip · keep remote")
	default:
		field("Remote", "Different tip · keep remote")
	}
	if t.localOnly {
		field("Local", "Tip absent from fetched remote history")
	}
	if t.branchOnly {
		if r.section == readyGroup {
			field("Branch", "Eligible for local deletion")
		} else {
			field("Branch", "Keep")
		}
	} else if r.section == readyGroup {
		field("Worktree", "Eligible for removal")
		field("Branch", "Optional after removal")
	} else {
		field("Worktree", "Keep")
		field("Branch", "Checked out · keep")
	}
	if !t.branchOnly {
		field("Files", first(t.blocked, "Clean"))
		if r.id == "" {
			field("Pane", "No visible pane")
		}
	} else {
		field("Checkout", first(t.checkedPath, "Not checked out"))
	}
	if r.id != "" {
		field("Pane", m.previewLocation(r.pane, 0))
		field("Agent", m.agentLabel(r.pane))
	}
	if !t.branchOnly {
		field("Disk", m.trees.sizes[t.path])
	}
	field("Commit", ansi.Truncate(t.head, 12, ""))
	if t.committed > 0 {
		field("Last commit", time.Unix(t.committed, 0).Local().Format("2006-01-02")+" · "+m.elapsed(t.committed)+" ago")
	}
	field("Path", first(t.path, t.root))
	add("", text, false)
	if r.section == readyGroup {
		if t.branchOnly {
			add("Ctrl-K  Delete local branch", green, true)
		} else {
			add("Ctrl-K  Remove worktree · optionally delete local branch", green, true)
		}
		add("Checks repeat before removal. Git may keep the branch.", muted, false)
	} else {
		add("Cleanup disabled until all checks pass.", muted, false)
	}
	if t.ignored != "" {
		paths := strings.Split(t.ignored, "\x00")
		add("", text, false)
		add(fmt.Sprintf("IGNORED FILES  %d", len(paths)), peach, true)
		for i, path := range paths {
			if i == 100 {
				add(fmt.Sprintf("… %d more", len(paths)-i), muted, false)
				break
			}
			field(ignoredKind(path), strings.TrimSpace(path+"  "+m.trees.ignoredSizes[t.path][path]))
		}
	}
	for len(lines) < h {
		add("", text, false)
	}
	return lines
}
