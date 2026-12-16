package main

import (
	"fmt"
	"sort"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var placeholders = [tabCount]string{
	"Search sessions, windows and panes…",
	"Search requests and tasks…",
	"Search agents and projects…",
	"Search reminders…",
	"Search history…",
	"Search everything…",
}

type qualifier struct {
	prefix byte
	value  string
}

type searchQuery struct {
	filters  []qualifier
	term     string
	paneOnly bool
}

// Only leading tokens are filters. Paths and the rest of the fuzzy query stay intact.
func parseSearch(q string) searchQuery {
	var result searchQuery
	for {
		q = strings.TrimLeft(q, " ")
		token, rest, _ := strings.Cut(q, " ")
		if token == "" || !strings.ContainsAny(token[:1], "@#/") || token[0] == '/' && strings.Contains(token[1:], "/") {
			result.term = strings.TrimSpace(q)
			return result
		}
		result.filters = append(result.filters, qualifier{token[0], strings.ToLower(token[1:])})
		result.paneOnly = result.paneOnly || token[0] != '/'
		q = rest
	}
}

func (q searchQuery) matches(p pane, past *event) bool {
	for _, f := range q.filters {
		field := p.sname
		if f.prefix != '/' && past == nil && !p.claimed && !p.running && p.state == "" && p.mark.until == 0 {
			return false
		}
		switch f.prefix {
		case '@':
			field = p.agent
		case '#':
			if past != nil {
				field = past.kind
			} else {
				field = p.status()
			}
		}
		if !strings.Contains(strings.ToLower(field), f.value) {
			return false
		}
	}
	return true
}

func (m *model) searchFocused() bool {
	return !m.blurred && !m.busy && !m.help && m.overlay == nil && m.prompt == nil
}
func (m *model) searchY() int {
	if m.framed() {
		return m.tabsY() + 2
	}
	return 1
}

func (m *model) filterSearch() tea.Cmd {
	c := m.cur()
	c.key, c.index = "", 0
	m.rebuild()
	return m.resetPreview()
}

func (m *model) editSearch(msg tea.Msg) tea.Cmd {
	c := m.cur()
	before := c.input.Value()
	c.input, _ = c.input.Update(msg)
	if before == "" && strings.HasPrefix(c.input.Value(), ">") && m.ready && m.err == nil {
		query := strings.TrimPrefix(c.input.Value(), ">")
		c.input.Reset()
		m.openAction("ctrl+k")
		if query != "" && m.overlay != nil {
			m.overlay.filterActions(tea.PasteMsg{Content: query})
		}
		return nil
	}
	if before == c.input.Value() {
		return nil
	}
	return m.filterSearch()
}

func filterColor(prefix byte) string {
	switch prefix {
	case '@':
		return mauve
	case '#':
		return peach
	case '/':
		return green
	case '>':
		return sapphire
	}
	return lavender
}

// Offer only complete, searchable tokens. The text after a space stays fuzzy.
func (m *model) filterSuggestions() []string {
	in := m.cur().input
	q := in.Value()
	start := strings.LastIndexByte(q, ' ') + 1
	prior := parseSearch(q[:start])
	token := parseSearch(q[start:])
	if prior.term != "" || len(token.filters) != 1 {
		return nil
	}
	prefix, value := token.filters[0].prefix, token.filters[0].value
	if !m.searchFocused() || in.Position() != len([]rune(q)) {
		return nil
	}
	seen := map[string]bool{}
	var options []string
	ps := m.ps
	if m.tab == recent {
		ps = nil
		for _, r := range historyRows(m.ps, q[:start], m.historyCutoff()) {
			p := r.pane
			p.state = r.history.kind
			p.mark.until = 0
			ps = append(ps, p)
		}
	}
	for _, p := range ps {
		if m.tab != recent && !prior.matches(p, nil) {
			continue
		}
		candidate := p.sname
		switch prefix {
		case '@', '#':
			if !p.claimed && !p.running && p.state == "" && p.mark.until == 0 {
				continue
			}
			candidate = p.agent
			if prefix == '#' {
				candidate, _, _ = strings.Cut(p.status(), " ")
			}
		}
		candidate = strings.ToLower(candidate)
		if candidate == value {
			return nil
		}
		if candidate == "" || seen[candidate] || strings.Contains(candidate, " ") || !strings.HasPrefix(candidate, value) {
			continue
		}
		seen[candidate] = true
		options = append(options, string(prefix)+candidate)
	}
	sort.Strings(options)
	return options
}

func (m *model) completion() string { return m.suffix(m.filterSuggestions()) }
func (m *model) suffix(options []string) string {
	input := m.cur().input
	if !m.searchFocused() || input.Position() != len([]rune(input.Value())) {
		return ""
	}
	if len(options) > 0 {
		return strings.TrimPrefix(options[0], strings.ToLower(input.Value()[strings.LastIndexByte(input.Value(), ' ')+1:]))
	}
	return m.suggestion()
}

type searchField struct {
	prefix, tail, query, suffix string
	x, width, caret, start      int
}

// Draw and hit-test the same horizontally scrolled slice of the input.
func (m *model) searchField(w int) searchField {
	input := m.cur().input
	value := []rune(input.Value())
	f := searchField{prefix: " " + first(m.icon(""), "› ")}
	options := m.filterSuggestions()
	f.suffix = m.suffix(options)
	f.x = 1 + l.Width(f.prefix)
	total := len(m.list)
	if m.tab == overview {
		total = 0
		for _, n := range m.totals {
			total += n
		}
	}
	results := quantity(total, "result")
	if m.tab == recent {
		span := "All"
		if h := historyHours[m.historyRange]; h > 0 {
			span = fmt.Sprintf("%dh", h)
		}
		results = fmt.Sprintf("F4 %s · %d", span, total)
	} else if m.tab == pending && w >= 64 {
		n := m.cardCount()
		done := 0
		for _, r := range m.list[:n] {
			if r.state == "done" {
				done++
			}
		}
		results = fmt.Sprintf("%d waiting · %d working", n-done, len(m.list)-n)
		if done > 0 {
			results += fmt.Sprintf(" · %d done", done)
		}
	} else if w < 48 {
		results = fmt.Sprint(len(m.list))
	}
	f.tail = paint("  "+results+"  ", muted, surface, false)
	hints := ""
	if len(value) == 0 && w >= 96 && m.searchFocused() {
		hints = "@agent   #state   /session   >actions  "
	}
	if len(options) > 0 {
		if w >= 48 {
			hints = "Tab Complete"
		}
		extras := ""
		for _, option := range options[1:] {
			if l.Width(extras+option+hints+f.tail)+max(24, l.Width(options[0])+10) > w {
				break
			}
			extras += option + "   "
		}
		hints = extras + hints
	} else if len(value) > 0 && m.searchFocused() {
		if f.suffix != "" && w >= 98 {
			hints = "Ctrl-→ Complete    "
		}
		if w >= 72 {
			hints += "Ctrl-U Clear"
		}
	}
	f.tail = paint(hints, lavender, surface, false) + f.tail
	f.width = max(1, w-f.x-l.Width(f.tail)-1)
	return f.scroll(input)
}

func (f searchField) scroll(input textinput.Model) searchField {
	value := []rune(input.Value())
	before := string(value[:input.Position()])
	f.caret = l.Width(before)
	if f.caret >= f.width {
		visible := ansi.TruncateLeft(before, f.caret-f.width+1, "")
		f.start = input.Position() - len([]rune(visible))
		f.caret = l.Width(visible)
		// TruncateLeft may keep a wide character straddling the cut.
		for f.caret >= f.width && f.start < input.Position() {
			f.start++
			f.caret = l.Width(string(value[f.start:input.Position()]))
		}
	}
	f.query = string(value[f.start:])
	return f
}

func (m *model) searchBar(w int) string {
	f := m.searchField(w)
	accent := muted
	if m.searchFocused() {
		accent = sapphire
	}
	query := m.cur().input.Value()
	body := ""
	start := f.start
	remaining := len(parseSearch(query).filters)
	for _, part := range strings.SplitAfter(query, " ") {
		color := "#f5f5ff"
		if remaining > 0 && strings.TrimSpace(part) != "" {
			color = filterColor(part[0])
			remaining--
		}
		runes := []rune(part)
		if start >= len(runes) {
			start -= len(runes)
			continue
		}
		body += paint(string(runes[start:]), color, surface, true)
		start = 0
	}
	body += paint(f.suffix, muted, surface, false)
	if f.query == "" {
		body = paint(placeholders[m.tab], muted, surface, false)
	}
	inner := paint(f.prefix, accent, surface, true) + fill(body, f.width, surface) + f.tail
	return m.roundedRow(inner, surface, mantle)
}

func (m *model) placeCaret(x int) {
	f := m.searchField(m.innerWidth())
	if x < 0 || x >= f.x+f.width {
		return
	}
	pos := f.start
	for _, r := range f.query {
		width := l.Width(string(r))
		if f.x+width > x {
			break
		}
		f.x += width
		pos++
	}
	m.cur().input.SetCursor(pos)
}
