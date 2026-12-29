package main

import (
	l "charm.land/lipgloss/v2"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

type helpGroup struct {
	title, tone string
	items       [][2]string
}

var helpGroups = []helpGroup{
	{"Smart Search", sapphire, [][2]string{
		{"@codex", "Filter by agent"},
		{"#working", "Filter by state, e.g. #idle or #blocked"},
		{"/django", "Filter by session"},
		{">rename", "Find an action for the selected row"},
		{"DEMO-123", "Find a ticket"},
		{"@codex tests", "Filter first, then match text"},
		{"~tsts", "Fuzzy search within a field"},
		{"@claude #input", "Combine filters, e.g. @claude #input /work"},
		{"Tab", "Accept a suggested filter"},
		{"Ctrl-→", "Complete the suggested text"},
		{"Ctrl-U", "Clear the search"},
	}},
	{"Navigation", lavender, [][2]string{
		{"↑ ↓", "Select a row"},
		{"Enter", "Jump to selection"},
		{"F5", "Jump back to the previous Orbit pane"},
		{"← →", "Fold or expand with an empty search"},
		{"Tab", "Next view without a suggestion"},
		{"Shift-Tab", "Previous view"},
		{"Ctrl-A", "Switch Workspace and last activity view"},
		{"Ctrl-T", "Open Agents"},
		{"Ctrl-L", "Toggle compact rows"},
		{"F4", "History range · 24h, 1h, 3h, 6h, 12h"},
		{"F3", "Cycle graph range · click graph for History"},
	}},
	{"Workspace", green, [][2]string{
		{"Ctrl-K", "Search actions"},
		{"Ctrl-R", "Rename session, window or split pane"},
		{"Rename pane", "Use Ctrl-K to label a lone pane"},
		{"Ctrl-N", "Create session, window or split"},
		{"Ctrl-D", "Confirm detaching all session clients"},
		{"Ctrl-X", "Confirm killing the selected target"},
	}},
	{"Preview", mauve, [][2]string{
		{"Ctrl-P / F2", "Show or hide preview"},
		{"Ctrl-Y", "Switch details and terminal"},
		{"Space", "Expand details with an empty search"},
		{"Ctrl-F", "Expand terminal"},
		{"Ctrl-E", "Toggle full timeline"},
		{"PgUp / PgDn", "Scroll preview"},
	}},
	{"Requests", peach, [][2]string{
		{"Ctrl-G", "Acknowledge request"},
		{"Ctrl-Z", "Undo recent acknowledgement"},
		{"Esc", "Go back or close Orbit"},
		{"Ctrl-C", "Quit Orbit"},
	}},
	{"Jump to view", blue, [][2]string{
		{"Alt-1", "Workspace"}, {"Alt-2", "Requests in Overview"}, {"Alt-3", "Agents"},
		{"Alt-5", "History"}, {"Alt-6", "Overview"},
	}},
}

func (g helpGroup) lines(w int) []string {
	title := "  " + g.title + "  "
	lines := []string{ruledHeading(paint(title, g.tone, mantle, true), mantle, w)}
	for _, item := range g.items {
		key, label := item[0], item[1]
		tone := g.tone
		if strings.ContainsAny(key[:1], "@#/>") {
			tone = filterColor(key[0])
		}
		left := paint("  "+padded(key, 14), tone, mantle, true)
		if w < 46 {
			lines = append(lines, fill(left, w, mantle))
			left = paint("    ", text, mantle, false)
		}
		for _, part := range strings.Split(ansi.Wrap(label, w-l.Width(left)-1, ""), "\n") {
			lines = append(lines, fill(left+paint(part, text, mantle, false), w, mantle))
			left = fill("", l.Width(left), mantle)
		}
	}
	return lines
}

func (m *model) helpLines(w int) []string {
	groups := helpGroups
	if m.standalone {
		groups = nil
		for _, group := range helpGroups {
			if group.title == "Jump to view" || group.title == "Requests" {
				continue
			}
			items := group.items
			group.items = nil
			for _, item := range items {
				key := item[0]
				if strings.HasPrefix(key, "@") || strings.HasPrefix(key, "#") ||
					attentionShortcut(strings.ReplaceAll(strings.ToLower(key), "-", "+")) && !(key == "Tab" && group.title == "Smart Search") {
					continue
				}
				group.items = append(group.items, item)
			}
			groups = append(groups, group)
		}
		groups = append(groups, helpGroup{"Orbit", blue, [][2]string{
			{"Esc", "Go back or close Orbit"},
			{"Ctrl-C", "Quit Orbit"},
			{"Optional", "Install tmux-attention for agent views and history."},
		}})
	}
	if m.tab == overview && m.pr.provider != "" {
		groups = append(groups, helpGroup{"Smart Overview", accents[pulls], [][2]string{
			{"Enter", "Open PR or review cleanup candidates"},
			{"Ctrl-K", "Actions for the selected item"},
			{"Space", "Expand details with empty search"},
		}})
	}
	if m.pr.provider != "" {
		groups = append(groups, helpGroup{"Pull requests", accents[pulls], [][2]string{
			{"Alt-7", "My PRs and requested reviews"},
			{"F4", "PRs / Worktrees / Branches"},
			{"F10", "Toggle combined Cleanup inside PRs"},
			{"R / L", "Recovery / last receipt in Cleanup · empty search"},
			{"D / B", "Review details / back up and archive eligible selections"},
			{"Filter", "#pr PR links · #runtime local activity"},
			{"A", "Preview a read-only audit prompt · Enter copies"},
			{"Space", "Select safe row with empty search · Enter reviews"},
			{"Ctrl-A", "Select visible safe rows in cleanup lists"},
			{"Left / Right", "Fold / expand list groups"},
			{"Filter", "#safe #manual #contained #checkout #review #inuse #keep #protected"},
			{"Filter", "#delete #archive #files #media #inspect #merged #dirty #ignored #config #generated #rewritten"},
			{"PRs", "#action #ready #mine #reviews #changed"},
			{"Ctrl-G", "Open suggested PR action in browser"},
			{"Filter", "#unpushed #orphan #active #stale"},
			{"Enter", "Jump to matching pane or open PR"},
			{"Ctrl-O / F8", "Open PR / refresh list"},
			{"F9", "Open linked Jira issue"},
			{"Ctrl-F / Esc", "Expand PR details / return"},
			{"Ctrl-K", "Copy link or filtered report"},
			{"Search", "#conflict #threads #failing #pending #cancelled"},
			{"Exclude", "!#draft or !word"},
		}})
	}
	if m.widgets.enabled && !m.standalone {
		groups = append(groups, helpGroup{"Header", sapphire, [][2]string{
			{"F6 / Wheel", "Switch between Activity and Heatmap"},
			{"F7", "Pause or resume automatic rotation"},
		}})
	}
	var lines []string
	cols := 1
	if w >= 110 {
		cols = 2
	}
	width := w / cols
	for i := 0; i < len(groups); i += cols {
		if i > 0 {
			lines = append(lines, fill("", w, mantle))
		}
		if cols == 1 || i+1 == len(groups) {
			lines = append(lines, groups[i].lines(w)...)
			continue
		}
		left := groups[i].lines(width)
		right := groups[i+1].lines(w - width)
		lines = append(lines, strings.Split(l.JoinHorizontal(l.Top, strings.Join(left, "\n"), strings.Join(right, "\n")), "\n")...)
	}
	return lines
}

func (m *model) helpHeight() int {
	// Reserve a title, footer rule and key hints, plus the outer frame.
	h := m.h - 3 - m.footerGap()
	if m.framed() {
		h -= 2
	}
	return max(1, h)
}

func (m *model) scrollHelp(delta int) {
	limit := max(0, len(m.helpLines(m.innerWidth()))-m.helpHeight())
	m.helpOffset = max(0, min(limit, min(limit, m.helpOffset)+delta))
}

func (m *model) helpKey(k string) {
	switch k {
	case "up", "k":
		m.scrollHelp(-1)
	case "down", "j":
		m.scrollHelp(1)
	case "pgup":
		m.scrollHelp(-m.helpHeight())
	case "pgdown", "space", " ":
		m.scrollHelp(m.helpHeight())
	case "home":
		m.helpOffset = 0
	case "end":
		m.helpOffset = len(m.helpLines(m.innerWidth()))
	default:
		m.help = false
	}
}

func (m *model) renderHelp() string {
	w, h := m.innerWidth(), m.helpHeight()
	rows := m.helpLines(w)
	start := min(m.helpOffset, max(0, len(rows)-h))
	end := min(len(rows), start+h)
	title := paint("  ◉ ORBIT  ", lavender, mantle, true) + paint("Help", text, mantle, true)
	count := paint(fmt.Sprintf("%d–%d / %d  ", start+1, end, len(rows)), muted, mantle, false)
	lines := append([]string{pair(title, count, w, mantle)}, rows[start:end]...)
	for i := end - start; i < h; i++ {
		lines = append(lines, fill("", w, mantle))
	}
	hints := " Esc Back   ↑↓ Scroll   PgUp/PgDn Page"
	if len(rows) <= h {
		hints = " Esc Back   ? Close help"
	}
	return m.finish(lines, hints)
}
