package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var cleanupTokens = [...]string{"#safe", "#review", "#inuse", "#keep", "#protected"}

type cleanupSummary struct {
	inspect                          int
	files, dirty, archives, removals int
	counts                           [len(treeGroups)]int
	paths                            string
}

func (m *model) showCleanupSummary() bool {
	return m.treeView() && m.h >= 22
}

// Use the same geometry for rendering and clicks. Counts cover the full scan.
func (m *model) cleanupBar(w int) (string, []tabHit) {
	if m.trees.run != nil {
		return fill(paint("  Cleanup running · selection paused", sapphire, mantle, false), w, mantle), nil
	}
	if m.trees.loading {
		return fill(paint("  "+first(m.trees.scanStatus, "Checking…"), sapphire, mantle, false), w, mantle), nil
	}
	if m.trees.unified && len(m.trees.marks) > 0 && m.trees.audit {
		label := fmt.Sprintf("Preview prompt · %d", len(m.trees.marks))
		return fill(m.pill(label, peach, tint(peach), mantle), w, mantle), []tabHit{{len(cleanupTokens), 0, ansi.StringWidth(label) + 2}}
	}
	s := m.trees.summary
	names := [...]string{"Safe", "Review", "Active", "Keep", "Protected"}
	var hits []tabHit
	line := ""
	for i := range names {
		n := s.counts[i]
		label := fmt.Sprintf(" %s %d ", names[i], n)
		if w < 65 {
			short := [...]string{"Safe", "Rev", "Use", "Keep", "Lock"}
			label = fmt.Sprintf(" %s %d ", short[i], n)
			if w < 48 {
				label = fmt.Sprintf(" %s%d ", names[i][:1], n)
			}
		}
		x := ansi.StringWidth(line)
		if x+len(label) > w {
			break
		}
		color := treeGroups[i].color
		if n == 0 {
			color = muted
		}
		if m.cur().input.Value() == cleanupTokens[i] {
			line += paint(label, color, tint(color), true)
		} else {
			line += paint(label, color, mantle, n > 0)
		}
		hits = append(hits, tabHit{i, x, x + len(label)})
	}
	if s.counts[readyGroup] > 0 && (m.cur().input.Value() == "" || m.cur().input.Value() == "#safe" || m.trees.marks != nil) {
		size := ""
		if !m.trees.branchMode && s.paths != "" && m.trees.overviewSize.paths == s.paths {
			size = m.trees.overviewSize.label
		}
		if size != "" && ansi.StringWidth(line)+len(size)+19 <= w {
			line += paint("  ≈ "+size+"  ", muted, mantle, false)
		}
		x := ansi.StringWidth(line)
		action := " Select safe "
		if m.trees.marks != nil {
			action = fmt.Sprintf(" Review selected %d ", len(m.trees.marks))
			if x+len(action) > w {
				action = fmt.Sprintf(" Review %d ", len(m.trees.marks))
			}
		}
		if x+len(action) <= w {
			hits = append(hits, tabHit{len(names), x, x + len(action)})
			line += m.pill(strings.TrimSpace(action), green, tint(green), mantle)
		}
	}
	if s.inspect > 0 && m.trees.marks == nil {
		x := ansi.StringWidth(line)
		label := fmt.Sprintf("Inspect merged %d", s.inspect)
		if x+len(label)+4 <= w {
			line += "  " + m.pill(label, peach, tint(peach), mantle)
			hits = append(hits, tabHit{len(names) + 1, x + 2, x + 4 + len(label)})
		}
	}
	return fill(line, w, mantle), hits
}

func (m *model) cleanupClick(x int) tea.Cmd {
	_, hits := m.cleanupBar(m.pullNavWidth())
	for _, hit := range hits {
		if x < hit.start || x >= hit.end {
			continue
		}
		if hit.tab == len(cleanupTokens) && m.trees.marks != nil {
			return m.previewBulk()
		}
		if len(m.trees.marks) > 0 {
			m.notice = "Esc to clear selection before filtering"
			return nil
		}
		m.trees.marks = nil
		if hit.tab == len(cleanupTokens) {
			m.cur().input.SetValue("#safe")
			cmd := m.filterSearch()
			m.selectReady(true)
			return cmd
		}
		q := "#inspect"
		if hit.tab < len(cleanupTokens) {
			q = cleanupTokens[hit.tab]
		}
		if m.cur().input.Value() == q {
			q = ""
		}
		m.cur().input.SetValue(q)
		return m.filterSearch()
	}
	return nil
}

func (m *model) cleanupSpace() bool {
	q := m.cur().input.Value()
	return m.trees.unified && strings.HasPrefix(q, "#") || q == "" || q == "#safe" || q == "#checkout" || q == "#archive" || q == "#delete"
}

func (m *model) selectReady(all bool) {
	if m.trees.run != nil || m.trees.loading || m.busy || m.err != nil {
		return
	}
	if m.trees.marks == nil {
		m.trees.marks = map[string]worktree{}
	}
	m.markTrees(all)
	if len(m.trees.marks) == 0 {
		m.trees.marks = nil
	}
}

func (m *model) safetyChecks(r row, add func(string, string, bool)) {
	t := r.tree
	check := func(ok bool, pass, fail string) {
		if ok {
			add("✓  "+pass, green, false)
		} else {
			add("!  "+fail, peach, false)
		}
	}
	if t.blocked == "Checking…" {
		add("Checking local files…", muted, true)
		return
	}
	if t.pendingCheck != "" {
		if !t.branchOnly {
			add("Files  "+first(t.blocked, "Clean"), text, false)
		}
		if t.merged > 0 {
			add(fmt.Sprintf("Merged #%d · exact tip", t.merged), green, false)
		}
		add(t.pendingCheck, muted, true)
		return
	}
	if r.section == readyGroup && t.archiveOnly() {
		add("Archive branch · retain all commits", green, true)
		add(fmt.Sprintf("✓  Merged #%d · exact tip", t.merged), green, false)
		add("✓  Changed files match the merge on origin/"+t.base, green, false)
		add("✓  No checkout or open PR", green, false)
		add("History differs · keep a local recovery ref", peach, true)
		add(t.archiveRef(), muted, false)
		add("Restore with git branch <name> <recovery-ref>", text, false)
		add("", text, false)
		return
	}
	if r.section == readyGroup && t.checkoutOnly() {
		add("✓  Exact merged PR · keep local branch", green, true)
		if t.integrated {
			add("✓  Tip in origin/"+t.base, green, false)
		} else {
			add("✓  Changed files match the merge", green, false)
		}
		add("✓  No local edits or untracked files", green, false)
		if t.plan.copies != "" {
			add("✓  Duplicates match the primary checkout", green, false)
		}
		if t.plan.generated != "" {
			add("✓  Disposable patterns matched", green, false)
		}
		if note := t.copyNotice(); note != "" {
			add(note, peach, false)
		}
		if size := m.trees.sizes[t.path]; size != "" {
			add("Disk  "+size, lavender, true)
		}
		if m.trees.run != nil {
			add("Cleanup running", muted, false)
		} else if m.trees.loading {
			add("Cleanup locked during scan", muted, false)
		} else {
			add("Click checkbox or Space · Enter to review", green, true)
		}
		add("", text, false)
		return
	}
	if r.inspectFiles() {
		add("Merge verified · inspect ignored files", peach, true)
		add("Some files lack a verified copy or failed the disposable file checks.", text, false)
	}
	if t.protected {
		add("!  Protected branch", peach, true)
	} else if t.verified {
		add("✓  Unprotected branch", green, false)
	} else {
		add("!  Protection unverified", peach, false)
	}
	check(t.verified && t.merged > 0 && t.open == 0 && r.pr == nil, fmt.Sprintf("Merged #%d · exact tip", t.merged), first(t.verification, "Need an exact merged PR and no open PR"))
	if t.merged > 0 {
		reason := "Check origin/" + t.base + " ancestry"
		if t.matchedChanges {
			reason = "Changed files match the merge · history differs"
		}
		check(t.integrated, "Tip in origin/"+t.base, reason)
	}
	remote := "Remote tip matches"
	if t.remoteHead == "gone" {
		remote = "Remote branch removed"
	}
	check(t.remoteHead == "gone" || t.remoteHead != "" && t.remoteHead == t.head, remote, "Remote tip changed or unknown")
	check(!t.localOnly && t.ahead == 0, "No local-only tip detected", "Local-only tip or ahead of upstream")
	if t.branchOnly {
		check(t.checkedPath == "" && t.blocked == "", "No checkout", first(t.blocked, "Checked out"))
	} else {
		check(!t.dirty && t.blocked == "" && t.ignored == "", "Clean checkout", first(t.blocked, "Inspect ignored files"))
		if t.ignored != "" {
			add(fmt.Sprintf("   %d ignored entries · %s", 1+strings.Count(t.ignored, "\x00"), t.ignoredClass()), peach, false)
		}
		if t.ignoredClass() == "config" {
			for _, name := range strings.Split(t.ignored, "\x00") {
				if ignoredKind(name) == "config" {
					add("   Keep local config · "+name, peach, true)
					break
				}
			}
		}
		check(r.id == "", "No visible tmux pane", "In use · "+r.location())
		if size := m.trees.sizes[t.path]; size != "" {
			add("Disk  "+size, lavender, true)
		}
	}
	if m.trees.loading {
		add("Cleanup locked during scan", muted, false)
	} else if r.section == readyGroup {
		hint := "Space  Select    Ctrl-K  Actions"
		if m.cur().input.Value() != "" {
			hint = "Ctrl-A  Select safe    Ctrl-K  Actions"
		}
		if m.trees.marks != nil {
			hint = "Space  Toggle    Enter  Review"
		}
		add(hint, green, true)
	} else {
		add("Removal disabled", muted, true)
	}
	add("", text, false)
}
