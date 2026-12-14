package main

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
)

type panelState struct{ visible, terminal, manual bool }

func (m *model) restorePanel() {
	if m.saved == nil {
		return
	}
	m.preview, m.terminal, m.manual = m.saved.visible, m.saved.terminal, m.saved.manual
	if !m.manual {
		m.preview = m.w >= 120
	}
	m.saved = nil
	m.offset = 0
}
func (m *model) expand(terminal bool) {
	if m.saved != nil && terminal == m.terminal {
		m.restorePanel()
		return
	}
	if m.saved == nil {
		m.saved = &panelState{m.preview, m.terminal, m.manual}
	}
	m.preview, m.manual, m.terminal = true, true, terminal
	m.offset = 0
}
func (m *model) changeView(tab int) {
	m.restorePanel()
	m.tab = tab
	if tab != workspace {
		m.lastInbox = tab
	}
	m.auto = false
	m.rebuild()
}
func (m *model) scroll(delta int) {
	if !m.preview || m.w < 32 || m.h < 8 {
		return
	}
	h := m.bodyHeight() - 2
	limit := len(m.details(m.panelWidth(), h)) - h
	if m.terminal {
		delta = -delta
	}
	m.offset = max(0, min(limit, min(m.offset, limit)+delta))
}
func (m *model) leftWidth() int {
	if !m.preview {
		return m.innerWidth()
	}
	return m.innerWidth() - m.panelWidth() - 2 - m.gap()
}
func (m *model) counts() [tabCount]int {
	var c [tabCount]int
	for i := pending; i < tabCount; i++ {
		c[i] = len(inboxRows(m.ps, i))
	}
	return c
}

// Hit testing uses the same cell widths and collapse rules as the renderer.
func (m *model) mouse(v tea.MouseMsg) tea.Cmd {
	if m.busy || m.prompt != nil || m.overlay != nil || m.help || m.w < 32 || m.h < 8 {
		return nil
	}
	click := v.Button == tea.MouseButtonLeft && v.Action == tea.MouseActionPress
	delta := 0
	switch v.Button {
	case tea.MouseButtonWheelUp:
		delta = -1
	case tea.MouseButtonWheelDown:
		delta = 1
	}
	x, y := v.X, v.Y
	tabsY, bodyY := 0, 3
	if m.framed() {
		x -= 3
		tabsY = 2
		bodyY = 7
	}
	if x < 0 || x >= m.innerWidth() {
		return nil
	}
	old := m.selected().key
	if click && y == tabsY {
		_, hits := m.navigation(m.innerWidth(), m.counts())
		for _, b := range hits {
			if x >= b.start && x < b.end {
				m.changeView(b.tab)
				break
			}
		}
	} else {
		y -= bodyY
		if y < 0 || y >= m.bodyHeight() {
			return nil
		}
		if x >= m.leftWidth() {
			if delta != 0 && x >= m.leftWidth()+m.gap() {
				m.scroll(delta * 2)
			}
			return nil
		}
		if delta != 0 {
			m.move(m.cur().index + delta)
		} else if click {
			height := m.rowHeight()
			i := m.cur().top + y/height
			if i >= len(m.list) || (y/height+1)*height > m.bodyHeight() || height > 4 && y%height == height-1 {
				return nil
			}
			m.move(i)
		}
	}
	if old == m.selected().key {
		return nil
	}
	m.offset = 0
	m.repo = repository{}
	m.capture = ""
	return m.previewCmd()
}

type tabHit struct{ tab, start, end int }

var ticketKey = regexp.MustCompile("^[A-Z][A-Z0-9]+-[0-9]+\\b")

func (m *model) extraAction(key string) tea.Cmd {
	r := m.selected()
	if r.key == "" || m.err != nil {
		return nil
	}
	if key == "favorite" {
		value := "1"
		if r.favorite {
			value = "0"
		}
		m.busy = true
		m.epoch++
		return func() tea.Msg {
			if _, err := tm("set-option", "-p", "-t", r.id, "@orbit_favorite", value); err != nil {
				return result("Pin update failed")
			}
			if value == "1" {
				return result("Pinned in Active")
			}
			return result("Unpinned")
		}
	}
	value := map[string]string{"copy-path": r.path, "copy-branch": m.repo.branch, "copy-ticket": ticketKey.FindString(r.project)}[key]
	if value == "" {
		return nil
	}
	return func() tea.Msg {
		// Use stdin so even strings ending in a semicolon remain literal data.
		if err := copyBuffer(value); err != nil {
			return copyResult("Copy failed")
		}
		return copyResult("Copied to tmux buffer")
	}
}

type copyResult string

func copyBuffer(value string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "tmux", "load-buffer", "-w", "-")
	cmd.Stdin = strings.NewReader(value)
	return cmd.Run()
}

func (m *model) workingRows(body []string, w, h int, all []row) []string {
	if !m.framed() || m.tab != pending || m.cur().query != "" || len(body)+3 > h || w == 0 {
		return body
	}
	shown := false
	for _, r := range all {
		if !r.running || r.state != "" || r.mark.until > 0 {
			continue
		}
		if len(body) == h {
			break
		}
		if !shown {
			shown = true
			body = append(body, fill("", w, base), fill(paint("  Currently working   ·   Ctrl-T", blue, base, true), w, base))
		}
		status, t, _ := m.badge(r.pane)
		left := paint("  "+m.identity(r.pane)+"   "+first(projectName(r.project), r.task, r.wname), text, base, false)
		body = append(body, pair(left, paint(" "+status+" "+t+"  ", muted, base, false), w, base))
	}
	return body
}

func (m *model) panelBorder(w, h, start, total int) string {
	note := ""
	if total > h {
		note = fmt.Sprintf(" %d–%d / %d  PgUp PgDn ", start+1, start+h, total)
		if l.Width(note) > w-2 {
			note = fmt.Sprintf(" %d/%d ", start+h, total)
		}
	}
	return paint("╰"+strings.Repeat("─", w-l.Width(note))+note+"╯", muted, crust, false)
}
