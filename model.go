package main

import (
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

const (
	session = iota
	window
	leaf
)

type row struct {
	cleanup *cleanupCounts
	tree    *worktree
	pr      *pullRequest
	history event
	pane
	key, parent              string
	section                  overviewSection
	folded                   bool
	summary                  string
	kind, count              int
	single, last, parentLast bool
}

func (r row) hasChildren() bool { return r.kind == session || r.kind == window && !r.single }

func (r row) destination() string {
	if r.kind == session {
		return r.session + ":"
	}
	if r.kind == window {
		return r.session + ":" + r.window
	}
	return r.target()
}

func agents(ps []pane) []row {
	seen := map[string]bool{}
	var out []row
	for _, p := range ps {
		if seen[p.id] || (!p.claimed && !p.running) {
			continue
		}
		seen[p.id] = true
		out = append(out, row{pane: p, key: p.id, kind: leaf})
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.favorite != b.favorite {
			return a.favorite
		}
		if a.running != b.running {
			return a.running
		}
		return a.started > b.started
	})
	return out
}

type cursor struct {
	input      textinput.Model
	index, top int
	key        string
}

func rows(ps []pane, tab int, q string, closed map[string]bool) []row {
	if tab == recent {
		return historyRows(ps, q, 0)
	}
	var out []row
	query := parseSearch(q)
	term := query.term
	matches := func(p pane) bool {
		if !query.matches(p, nil) {
			return false
		}
		if len(query.words) == 0 {
			return true
		}
		state := ""
		if p.hasAgentState() {
			for _, word := range query.words {
				if strings.EqualFold(p.status(), word) {
					state = word
				}
			}
		}
		return query.matchesText(p, state, p.activity, p.mark.reason, readable(p.mark.reason))
	}
	if tab == overview {
		return overviewRows(ps, matches, query.paneOnly || ticketKey.MatchString(strings.ToUpper(term)))
	}
	if tab != workspace {
		// Match the requested parent before inboxRows and agents deduplicate links.
		if q != "" {
			var filtered []pane
			for _, p := range ps {
				if matches(p) {
					filtered = append(filtered, p)
				}
			}
			ps = filtered
		}
		out = inboxRows(ps, tab)
		if tab == pending {
			for _, r := range agents(ps) {
				if r.running && r.state == "" && r.mark.until == 0 {
					out = append(out, r)
				}
			}
		}
		return out
	}
	counts := map[string]int{}
	for _, p := range ps {
		counts[p.session+":"+p.window]++
	}
	si := -1
	lastWindow := ""
	for _, p := range ps {
		if !matches(p) {
			continue
		}
		wk := p.session + ":" + p.window
		if si < 0 || out[si].key != p.session {
			si = len(out)
			out = append(out, row{pane: p, key: p.session, kind: session})
		}
		if lastWindow != wk {
			lastWindow = wk
			out[si].count++
			if q == "" && closed[p.session] {
				continue
			}

			out = append(out, row{pane: p, key: wk, parent: p.session, kind: window, count: counts[wk], single: counts[wk] == 1})
		}
		if q == "" && closed[p.session] {
			continue
		}
		if counts[wk] > 1 && (q != "" || !closed[wk]) {
			out = append(out, row{pane: p, key: p.target(), parent: wk, kind: leaf})
		}
	}
	// Find the final visible sibling, including expanded windows.
	seenParent := map[string]bool{}
	for i := len(out) - 1; i >= 0; i-- {
		out[i].last = !seenParent[out[i].parent]
		seenParent[out[i].parent] = true
	}
	last := false
	for i := range out {
		if out[i].kind == window {
			last = out[i].last
		}
		if out[i].kind == leaf {
			out[i].parentLast = last
		}
	}
	return out
}

type model struct {
	dashboard                    *orbitClient
	jumping                      bool
	trees                        treeState
	pr                           pullState
	worker                       workerStatus
	standalone                   bool
	previous, visit, visitRecord string
	returning                    bool
	recap                        []row
	orbitSymbols                 bool
	softCaps, squareFrameEnabled bool
	dimBackdrop                  bool
	orby                         int
	icons                        statusIcons
	blurred                      bool

	folded                                 [sectionCount]bool
	totals                                 [sectionCount]int
	compact                                bool
	hoverKey, hoverPane                    string
	capturing                              bool
	hoverTab                               int // one based
	saved                                  *panelState
	activityRange, historyRange            int
	curve                                  bool
	widgets                                headerWidgets
	transition                             *activityTransition
	sessionLines                           map[string][12]int
	glide                                  *selectionGlide
	helpOffset                             int
	feedback                               activityFeedback
	plain, static                          bool
	frame                                  int
	now, expires                           time.Time
	repo                                   repository
	overlay                                *dialog
	auto, busy                             bool
	lastInbox, epoch                       int
	notice                                 string
	queued                                 []queuedAck
	expandedHistory                        bool
	ps                                     []pane
	list                                   []row
	views                                  [tabCount]cursor
	tab, w, h                              int
	closed                                 map[string]bool
	preview, manual, terminal, help, ready bool
	err                                    error
	jump, capture                          string
	generation, offset                     int
}

func newModel(inbox bool) *model {
	m := &model{icons: defaultIcons(), now: time.Now(), plain: os.Getenv("ORBIT_PLAIN") == "1", static: os.Getenv("ORBIT_STATIC") == "1", closed: map[string]bool{}, auto: inbox, lastInbox: workspace}
	newCursor := func() cursor {
		input := textinput.New()
		input.Prompt = ""
		input.SetVirtualCursor(false)
		input.Focus()
		return cursor{input: input}
	}
	for i := range m.views {
		m.views[i] = newCursor()
	}
	m.pr.folded[3] = true
	for i := range m.trees.folded {
		m.trees.folded[i][protectedGroup] = true
	}
	m.trees.cleanupCursor = newCursor()
	for _, g := range []overviewSection{activeGroup, keepGroup, protectedGroup} {
		m.trees.folded[2][g] = true
	}
	m.trees.cursor = newCursor()
	m.trees.branchCursor = newCursor()
	m.trees.sizes = map[string]string{}
	if inbox {
		m.tab = pending
	}
	return m
}

func (m *model) cur() *cursor {
	if m.treeView() {
		if m.trees.unified {
			return &m.trees.cleanupCursor
		}
		if m.trees.branchMode {
			return &m.trees.branchCursor
		}
		return &m.trees.cursor
	}
	return &m.views[m.tab]
}

func (m *model) selected() row {
	if len(m.list) == 0 || m.list[m.cur().index].folded {
		return row{}
	}
	return m.list[m.cur().index]
}

func (m *model) cardCount() int {
	if m.tab != pending {
		return len(m.list)
	}
	return sort.Search(len(m.list), func(i int) bool { return m.list[i].state == "" })
}

func (m *model) canManageMarker() bool {
	r := m.selected()
	return r.pr == nil && r.mark.until == 0 && r.state != "" && (m.tab == pending || m.tab == overview && r.kind == leaf && r.section != away)
}

func (m *model) move(i int) {
	c := m.cur()
	c.index = max(0, min(i, len(m.list)-1))
	c.key = ""
	if len(m.list) > 0 {
		c.key = m.list[c.index].key
	}
	layout := m.listLayout()
	c.top = max(layout.first(c.index), min(c.top, c.index, layout.first(len(m.list)-1)))
}

func (m *model) rebuild() {
	m.glide = nil
	c := m.cur()
	if m.treeView() {
		m.list = m.treeRows(c.input.Value())
	} else if m.tab == pulls {
		m.list = m.pullRows(c.input.Value())
		if c.input.Value() == "" {
			m.list = m.foldedPullRows(m.list)
		}
	} else if m.tab == recent {
		m.list = historyRows(m.ps, c.input.Value(), m.historyCutoff())
	} else {
		m.list = rows(m.queuePanes(m.tab), m.tab, c.input.Value(), m.closed)
	}
	if m.tab == overview && len(m.queued) > 0 {
		m.list = slices.DeleteFunc(m.list, func(r row) bool {
			return r.kind == leaf && slices.ContainsFunc(m.queued, func(a queuedAck) bool { return a.current(r) })
		})
	}
	if m.tab == overview {
		// Expire pane rows before merging PRs so a ready PR remains visible.
		m.list = slices.DeleteFunc(m.list, func(r row) bool {
			if r.section != completed {
				return false
			}
			e := r.completionEvent()
			return completionExpired(m.now.Unix(), e.at, e.reason)
		})
		m.addOverviewItems(c.input.Value())
		m.addRecap()
		m.groupSections()
	}
	for i, r := range m.list {
		if c.key != "" && r.key == c.key {
			m.move(i)
			return
		}
	}
	i := c.index
	if m.tab != recent && m.tab != pulls && c.key == "" && c.input.Value() != "" {
		// Keep the tree ordered while focusing the strongest destination.
		best, bestSession := -1, 0
		q := strings.ToLower(parseSearch(c.input.Value()).term)
		for j, r := range m.list {
			score := 0
			if !r.hasChildren() {
				score = 1
			}
			name := r.sname
			if r.kind == window {
				name = r.wname
			} else if r.kind == leaf {
				name = r.label
			}
			if q != "" && strings.EqualFold(name, q) {
				score = 5
			} else if !r.hasChildren() {
				for _, value := range []string{r.sname, r.wname, r.label, r.project, r.task, r.command, r.agent} {
					if q != "" && strings.HasPrefix(strings.ToLower(value), q) {
						score = 3
						break
					}
					if strings.Contains(strings.ToLower(value), q) {
						score = 2
					}
				}
			}
			// Linked panes can match through a shared path or task. Prefer the
			// named session for a compound query such as workUniqueTask.
			sessionPrefix := 0
			if strings.HasPrefix(q, strings.ToLower(r.sname)) {
				sessionPrefix = len(r.sname)
			}
			if score > best || score == best && sessionPrefix > bestSession {
				i = j
				best, bestSession = score, sessionPrefix
			}
		}
	}
	m.move(i)
}

func (m *model) fold(right bool) {
	r := m.selected()
	if r.key == "" {
		return
	}
	if right {
		if !r.hasChildren() {
			return
		}
		if m.closed[r.key] && m.cur().input.Value() == "" {
			delete(m.closed, r.key)
			m.rebuild()
		} else {
			m.move(m.cur().index + 1)
		}
	} else if r.hasChildren() && !m.closed[r.key] && m.cur().input.Value() == "" {
		m.closed[r.key] = true
		m.rebuild()
	} else {
		for i, v := range m.list {
			if v.key == r.parent {
				m.move(i)
				break
			}
		}
	}
}

type refresh int
type loaded struct {
	epoch int
	data  snapshot
}
type captured struct {
	gen  int
	text string
}

func (m *model) previewCmd() tea.Cmd {
	if m.tab == overview {
		return tea.Batch(m.measureOverview(), m.previewSelection())
	}
	return m.previewSelection()
}

func (m *model) previewSelection() tea.Cmd {
	m.generation++
	m.capturing = false
	if m.treeView() {
		m.stopPullDetail()
		return tea.Batch(m.requestTrees(false), m.treeSizeCmd(), m.measureOverview())
	}
	if m.tab == overview && m.selected().overviewItem() {
		return m.requestPullDetail()
	}
	if m.tab == pulls {
		return tea.Batch(m.requestPulls(false), m.requestPullDetail())
	}
	m.stopPullDetail()
	r := m.selected()
	if !m.preview || r.key == "" {
		return nil
	}
	g := m.generation
	if !m.terminal {
		m.capture = ""
		dir := r.previewSource(m.ps).directory()
		if r.kind == session || dir == "" || r.hasChildren() && m.pr.provider == "" {
			return nil
		}
		return inspectProject(g, dir, m.pr.provider != "")
	}
	if m.offset > 0 && m.capture != "" {
		return nil
	}
	m.capturing = true
	return capturePane(g, r.destination())
}

func (m *model) Init() tea.Cmd { return tea.Batch(tick(), func() tea.Msg { return load() }) }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case doctorResult:
		if m.overlay != nil && m.overlay == v.dialog {
			m.overlay.doctor = &v.doctorPanel
		}
		return m, nil
	case overviewSize:
		return m, m.applyOverviewSize(v)
	case treeSize:
		return m, m.applyTreeSize(v)
	case bulkPrepared:
		return m, m.applyBulkPrepared(v)
	case treeUpdate:
		return m, m.applyTreeUpdate(v)
	case historyResult:
		m.applyHistory(v)
	case recoveryList:
		return m, m.applyRecoveryList(v)
	case bulkRun:
		return m, m.applyBulkRun(v)
	case pullDetailResult:
		if m.pr.detail.pending == v.job {
			m.stopPullDetail()
			if m.pr.detail.cache == nil {
				m.pr.detail.cache = make(map[string]pullDetail)
			}
			m.pr.detail.cache[v.job.key] = v.detail
		}
		return m, nil
	case pullJump:
		r := m.selected()
		if m.tab == pulls && m.overlay == nil && !m.help && r.key == v.key && r.destination() == v.target && m.err == nil {
			if !v.valid {
				m.notice = "Branch changed · F8 to refresh"
				return m, nil
			}
			m.jump = v.target
			return m, m.quitWhenIdle()
		}
		return m, nil
	case pullUpdate:
		m.pr.loading = v.next != nil
		if !m.pr.loading {
			m.pr.next = time.Now().Add(m.pr.interval)
			if v.data.warning == "" && !v.data.stamp.IsZero() {
				m.pr.next = v.data.stamp.Add(m.pr.interval)
			}
		}
		if !v.data.stamp.IsZero() || v.data.warning != "" || m.pr.stamp.IsZero() {
			m.pr.pullData = v.data
			for i := range m.pr.items {
				m.pr.items[i].refreshPending = m.pr.loading || v.data.warning != ""
			}
		}
		if m.tab == pulls || m.tab == overview {
			old := m.selected().key
			m.rebuild()
			if old != m.selected().key {
				m.offset = 0
			}
			if m.overlay != nil && !m.overlay.current(m.selected(), m.ps) {
				m.overlay = nil
			}
		}
		if m.tab == overview {
			return m, tea.Batch(v.next, m.previewCmd())
		}
		return m, tea.Batch(v.next, m.requestPullDetail())
	case glideStep:
		if m.glide == nil || v.glide != m.glide {
			return m, nil
		}
		if v.at.Sub(m.glide.start) >= glideDuration {
			m.glide = nil
			return m, nil
		}
		m.glide.position = m.glide.at(v.at)
		return m, m.glide.next()
	case activityStep:
		if m.transition == nil || v.transition != m.transition {
			return m, nil
		}
		m.transition.frame++
		if m.transition.frame >= activityFrames {
			m.transition = nil
			return m, nil
		}
		return m, m.transition.next()
	case pulse:
		m.now = time.Time(v)
		m.frame = (m.frame + 1) % 80
		m.rotateWidgets()
		if m.notice != "" && !m.expires.IsZero() && !m.now.Before(m.expires) {
			m.notice = ""
			m.expires = time.Time{}
		}
		if len(m.dispatchableAcks()) > 0 && !m.busy && !m.now.Before(m.queued[0].due) {
			a := m.queued[0]
			m.queued = m.queued[1:]
			m.epoch++
			m.busy = true
			return m, tea.Batch(tick(), a.run())
		}
		if m.frame%framesPerSecond == 0 && !m.selected().overviewItem() && m.terminal && m.preview && !m.capturing && m.offset == 0 && m.selected().key != "" && m.err == nil {
			m.capturing = true
			return m, tea.Batch(tick(), capturePane(m.generation, m.selected().destination()))
		}
		return m, tick()
	case tea.BlurMsg:
		m.blurred = true
	case tea.FocusMsg:
		m.blurred = false
	case tea.WindowSizeMsg:
		if m.overlay != nil && m.overlay.key == "tree-bulk" && (v.Width != m.w || v.Height != m.h) {
			m.overlay.index = 0
		}
		m.glide = nil
		m.widgets.hover = false
		m.w, m.h = v.Width, v.Height
		if !m.manual {
			m.preview = m.w >= 120
		}
		m.move(m.cur().index)
		if m.terminal && m.offset > 0 && m.h >= 8 && m.w >= 32 {
			m.scroll(0)
		}
		return m, m.previewCmd()
	case refresh:
		if int(v) != m.epoch || m.busy {
			return m, nil
		}
		var scan tea.Cmd
		if m.tab == overview && m.pr.provider == "github" && !m.help && m.overlay == nil {
			scan = m.requestTrees(false)
		}
		return m, tea.Batch(scan, func() tea.Msg { return loaded{int(v), load()} })
	case loaded:
		if v.epoch == m.epoch {
			return m.Update(v.data)
		}
	case result:
		m.notice = string(v)
		m.expires = time.Now().Add(3 * time.Second)
		m.epoch++
		epoch := m.epoch
		return m, func() tea.Msg { return loaded{epoch, load()} }
	case snapshot:
		prev := m.selected()
		source := prev.previewSource(m.ps)
		if v.err == nil {
			m.trackChanges(v.panes)
		}
		m.ready = true
		m.busy = false
		m.err = v.err
		if v.err == nil {
			if v.icons.working != "" {
				m.icons = v.icons
			}
			m.ps = v.panes
			m.worker = m.pr.workerStatus()
			m.standalone = v.standalone
			m.updateSessionLines()
			if m.standalone && m.tab != workspace && m.tab != pulls {
				m.restorePanel()
				m.tab, m.lastInbox, m.auto = workspace, workspace, false
			}
			m.reconcileAcks()
			if m.auto {
				m.auto = false
				if len(inboxRows(m.ps, pending)) == 0 && len(agents(m.ps)) > 0 {
					m.tab = active
					m.lastInbox = active
				}
			}
			m.rebuild()
		}
		current := m.selected()
		next := current.previewSource(m.ps)
		paneChanged := prev.key != current.key || source.id != next.id || source.ownership != next.ownership
		if paneChanged {
			m.offset = 0
			m.capture = ""
		}
		if paneChanged || prev.directory() != current.directory() {
			m.repo = repository{}
		}
		if m.overlay != nil && (m.err != nil || !m.overlay.current(current, m.ps)) {
			m.overlay = nil
			m.notice = "Target changed · action cancelled"
		}
		m.epoch++
		epoch := m.epoch
		var warm tea.Cmd
		if m.tab != pulls && m.pr.provider == "github" && (m.pr.next.IsZero() || m.tab == overview) {
			warm = m.requestPulls(false)
		}
		return m, tea.Batch(tea.Tick(3*time.Second, func(time.Time) tea.Msg { return refresh(epoch) }), m.previewCmd(), warm)
	case repository:
		if v.gen == m.generation {
			m.repo = v
		}
	case captured:
		if v.gen == m.generation {
			m.capturing = false
			// Wheel scrolling can pause the feed while a capture is in flight.
			if m.terminal && m.offset == 0 {
				m.capture = v.text
			}
		}
	case tea.MouseMsg:
		return m, m.mouse(v)
	case dashboardResult:
		m.jumping = false
		m.notice = v.message
		m.expires = time.Now().Add(4 * time.Second)
		if v.client != nil {
			m.dashboard = v.client
			m.previous = v.previous
			m.pr.origin = v.client.origin
		}
		return m, nil
	case copyResult:
		m.notice = string(v)
		m.expires = time.Now().Add(3 * time.Second)
	case tea.PasteMsg:
		if m.busy || m.help {
			return m, nil
		}
		if d := m.overlay; d != nil {
			if d.key == "tree-recovery" && !d.confirm && len(d.allRecords) > 0 {
				d.filterRecovery(d.input + v.Content)
			} else if d.key == "ctrl+k" {
				d.filterActions(tea.PasteMsg{Content: safe(v.Content)})
			} else if d.editing() && len(d.input) < 512 {
				d.input += safe(v.Content)
			}
			return m, nil
		}
		return m, m.editSearch(tea.PasteMsg{Content: safe(v.Content)})
	case tea.KeyPressMsg:
		return m.handleKey(v)
	}
	return m, nil
}
