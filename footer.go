package main

import (
	"fmt"
	"strings"
)

func (m *model) footerHints(w, left int) string {
	hints := " Enter Jump   Tab View   ^L Compact   ^K Actions   ^P Preview   ^Y Terminal   ? Help"
	if w < 75 {
		hints = " ↵ Jump  Tab View  ^K Actions  ? Help"
	}
	if m.standalone {
		hints = strings.Replace(hints, "Tab View", "↑↓ Select", 1)
	}
	if left == 0 {
		hints = " ^P Back   ^Y Mode   ↑↓ Select   Enter Jump"
	}
	switch m.tab {
	case overview:
		if len(m.list) > 0 && m.list[m.cur().index].folded {
			hints = " Enter Expand   Tab View   ? Help"
		} else if m.canManageMarker() {
			hints = " Enter Jump   ^G Ack   ^P Panel   ^K Actions   ? Help"
		} else if m.selected().kind == session && m.selected().key != "" {
			hints = " Enter Jump   → Workspace   ^P Panel   ^K Actions   ? Help"
		}
	case pending:
		hints = " ^T Agents   Tab View   ? Help"
		if m.canManageMarker() {
			hints = " Enter Jump   ↑↓ Move   ^G Ack   ^P Panel   ^K Actions   ? Help"
		} else if m.selected().key != "" {
			hints = " Enter Jump   ↑↓ Move   ^T Agents   ^P Panel   ^K Actions   ? Help"
		}
	}
	if m.tab == pulls {
		hints = " Enter Open   F8 Refresh   ^P Details   ^K Actions   Tab View   ? Help"
		if m.selected().id != "" {
			hints = " Enter Jump   ^O Open   F8 Refresh   ^P Details   ^K Actions   Tab View   ? Help"
		}
	}
	if m.treeView() {
		action := "Expand"
		if m.selected().id != "" {
			action = "Jump"
		} else if m.selected().pr != nil {
			action = "Open"
		}
		next := "Branches"
		if m.trees.branchMode {
			next = "PRs"
		}
		hints = " F4 " + next + "   Enter " + action + "   ^K Actions   F8 Refresh   ^P Details   ? Help"
		if m.trees.run == nil && !m.trees.loading && m.selected().tree != nil && m.selected().section == readyGroup && m.cleanupSpace() {
			hints = " Space Select   ^A All safe   ^K Actions   " + hints
		}
	} else if m.tab == pulls {
		hints = " F4 Worktrees  " + hints
	}
	if m.tab == pulls && m.selected().pr != nil && m.selected().pr.Jira.URL != "" {
		hints = strings.Replace(hints, "F8 Refresh", "F9 Jira   F8 Refresh", 1)
	}
	if m.compact {
		hints = strings.Replace(hints, "^L Compact", "^L Spacious", 1)
	}
	if m.tab == pulls {
		if m.saved != nil {
			hints = " Esc Back   PgUp PgDn Scroll   ↑↓ Select   " + strings.TrimSpace(strings.Replace(hints, "^P Details   ", "", 1))
		} else {
			hints = strings.Replace(hints, "F8 Refresh", "^F Expand   F8 Refresh", 1)
		}
	} else if m.saved != nil {
		hints = " Esc Back   ^Y Mode   PgUp Scroll   Enter Jump"
	}
	if m.tab == overview && m.selected().overviewItem() {
		hints = " Enter Open   ^K Actions   ^F Expand   Tab View   ? Help"
		if m.saved != nil {
			hints = " Esc Back   PgUp PgDn Scroll   Enter Open   ^K Actions"
		}
	}
	if r := m.selected(); (m.tab == pulls && !m.treeView() || m.tab == overview && r.overviewItem()) && r.pr != nil && len(r.pr.nextActions()) > 0 {
		hints = strings.Replace(hints, "^K Actions", "^G Next   ^K Actions", 1)
	}
	if m.tab == pulls && len(m.list) > 0 && m.list[m.cur().index].folded {
		hints = " Enter Expand   F4 Cycle   F8 Refresh   ? Help"
	}
	if m.treeView() && m.trees.marks != nil {
		hints = fmt.Sprintf(" %d selected   Space Toggle   ^A All safe   Enter Review   Esc Cancel", len(m.trees.marks))
	}
	if m.tab == pulls && !m.trees.unified && m.trees.marks == nil && m.saved == nil {
		hints = " F10 Cleanup  " + hints
	}
	if m.treeView() && m.trees.unified {
		hints = " Space Select   ^A Safe   F10 Back   ^K Actions   R Recovery   L History   A Audit prompt"
		if len(m.trees.marks) > 0 {
			hints = fmt.Sprintf(" %d selected   Enter Review   A Audit prompt   Esc Clear", len(m.trees.marks))
		}
	}
	if m.overlay != nil {
		hints = " y Confirm   n / Esc Cancel"
		if m.overlay.key == "doctor" {
			hints = " F8 Refresh   ↑↓ Scroll   Esc Close"
		}
		if m.overlay.reportPanel() {
			hints = " ↑↓ Browse   PgUp PgDn Page   Esc Back"
		}
		if m.overlay.key == "tree-audit" {
			hints = " Enter Copy to clipboard   PgUp PgDn Scroll   Esc Back"
		}
		if m.overlay.key == "tree-bulk" {
			hints = " D Details   PgUp PgDn Review   Esc Cancel"
		}
		if m.overlay.editing() {
			hints = " Enter Save   ^U Clear   Esc Cancel"
		}
		if m.overlay.key == "ctrl+k" {
			hints = " ↑↓ Choose   Enter Run   ^U Clear   Esc Back"
		}
	}
	if m.notice != "" {
		hints = " " + m.notice
	}
	if n := len(m.queued); n > 0 && m.overlay == nil {
		secs := max(1, min(5, int(m.queued[n-1].due.Sub(m.now).Seconds()+0.99)))
		undo := fmt.Sprintf(" ^Z Undo ack (%ds)", secs)
		if !m.static && w >= 60 {
			steps := max(0, min(10, int(m.queued[n-1].due.Sub(m.now).Seconds()*2+0.99)))
			undo += " " + strings.Repeat("━", steps) + strings.Repeat("┄", 10-steps)
		}
		if n > 1 {
			undo += fmt.Sprintf(" · %d queued", n)
		}
		hints = undo + "  " + hints
	}
	if m.busy {
		hints = " Updating…"
	}
	if m.err != nil {
		hints = " Refresh failed · jump disabled · retrying"
		if len(m.queued) > 0 {
			hints = " Refresh failed · acks paused · exit cancels queued acks"
		}
	}
	return hints
}
